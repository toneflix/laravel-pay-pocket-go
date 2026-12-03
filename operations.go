package paypocket

import (
	"context"
	"fmt"
	"net/netip"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
)

// scale is the decimal places of the balance columns.
const scale = 2

const (
	increment = "inc"
	decrement = "dec"
)

// Deposit deposits amount into the owner's wallet of walletType, creating
// the wallet on its first deposit. Empty notes store no notes.
//
// It returns an error matching [ErrInvalidWalletType] for a type that isn't
// configured and [ErrInvalidValue] for an amount that isn't positive.
func (p *PayPocket) Deposit(ctx context.Context, owner Owner, walletType string, amount numeric.Decimal, notes string) (bool, error) {
	if !p.cfg.HasWallet(walletType) {
		return false, newError(ErrInvalidWalletType, "Invalid deposit type.")
	}

	if amount.Sign() <= 0 {
		return false, newError(ErrInvalidValue, "Invalid value to deposit")
	}

	ip := ClientIP(ctx)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		wallet, _, err := model.FirstOrCreate[Wallet](ctx,
			db.Values{"owner_type": owner.Type, "owner_id": owner.ID, "type": walletType},
			nil,
		)
		if err != nil {
			return err
		}

		_, err = p.changeBalance(ctx, wallet.ID, increment, amount, notes, ip)

		return err
	})
	if err != nil {
		return false, err
	}

	return true, nil
}

// Pay pays orderValue from the owner's wallets in priority order, limited to
// allowedWallets unless it's empty. It returns a log for each wallet charged.
//
// It returns an error matching [ErrInsufficientBalance] when the wallets
// can't cover the order. Nothing is charged then.
func (p *PayPocket) Pay(ctx context.Context, owner Owner, orderValue numeric.Decimal, allowedWallets []string, notes string) ([]WalletsLog, error) {
	enough, err := p.HasSufficientBalance(ctx, owner, orderValue)
	if err != nil {
		return nil, err
	}

	if !enough {
		return nil, newError(ErrInsufficientBalance, "Insufficient balance to cover the order.")
	}

	ip := ClientIP(ctx)

	return db.TransactionValue(ctx, func(ctx context.Context) ([]WalletsLog, error) {
		wallets, err := p.ownedWallets(owner).LockForUpdate().Get(ctx)
		if err != nil {
			return nil, err
		}

		p.sort(wallets)

		remaining := orderValue
		logs := []WalletsLog{}

		for _, wallet := range wallets {
			allowed := len(allowedWallets) == 0 || slices.Contains(allowedWallets, wallet.Type)
			if !allowed || !wallet.HasBalance() {
				continue
			}

			deduct := remaining
			if wallet.Balance.Cmp(remaining) < 0 {
				deduct = wallet.Balance
			}

			log, err := p.changeBalance(ctx, wallet.ID, decrement, deduct, notes, ip)
			if err != nil {
				return nil, err
			}

			logs = append(logs, log)
			remaining = remaining.Sub(deduct)

			if remaining.Sign() <= 0 {
				break
			}
		}

		if remaining.Sign() > 0 {
			return nil, newError(ErrInsufficientBalance, "Insufficient total wallet balance to cover the order.")
		}

		return logs, nil
	})
}

// CheckBalance returns the owner's total balance across the configured
// wallets.
func (p *PayPocket) CheckBalance(ctx context.Context, owner Owner) (numeric.Decimal, error) {
	wallets, err := p.ownedWallets(owner).Get(ctx)
	if err != nil {
		return numeric.Decimal{}, err
	}

	total := numeric.FromInt(0)
	for _, wallet := range wallets {
		total = total.Add(wallet.Balance)
	}

	return total.Round(scale), nil
}

// WalletBalanceByType returns the balance of the owner's wallet of
// walletType.
//
// It returns an error matching [ErrInvalidWalletType] for a type that isn't
// configured and [ErrWalletNotFound] when the owner has no such wallet yet.
func (p *PayPocket) WalletBalanceByType(ctx context.Context, owner Owner, walletType string) (numeric.Decimal, error) {
	if !p.cfg.HasWallet(walletType) {
		return numeric.Decimal{}, newError(ErrInvalidWalletType, fmt.Sprintf("Invalid wallet type '%s'.", walletType))
	}

	wallet, err := p.ownedWallets(owner).WhereEq("type", walletType).First(ctx)
	if db.IsNotFound(err) {
		return numeric.Decimal{}, newError(ErrWalletNotFound, fmt.Sprintf("Wallet of type '%s' not found.", walletType))
	}

	if err != nil {
		return numeric.Decimal{}, err
	}

	return wallet.Balance.Round(scale), nil
}

// HasSufficientBalance reports whether the owner's total balance covers
// value.
func (p *PayPocket) HasSufficientBalance(ctx context.Context, owner Owner, value numeric.Decimal) (bool, error) {
	balance, err := p.CheckBalance(ctx, owner)
	if err != nil {
		return false, err
	}

	return balance.Cmp(value) >= 0, nil
}

// Wallets returns the owner's wallets of the configured types in priority
// order, at most one for each type.
func (p *PayPocket) Wallets(ctx context.Context, owner Owner) ([]Wallet, error) {
	wallets, err := p.ownedWallets(owner).Get(ctx)
	if err != nil {
		return nil, err
	}

	p.sort(wallets)

	return wallets, nil
}

// Logs returns one page of wallet's logs, newest first.
func (p *PayPocket) Logs(ctx context.Context, wallet Wallet, page pagination.Page) (*pagination.Paginator[WalletsLog], error) {
	return model.Query[WalletsLog]().
		WhereEq("loggable_type", model.MorphName[Wallet]()).
		WhereEq("loggable_id", wallet.ID).
		OrderByDesc("id").
		Paginate(ctx, page)
}

func (p *PayPocket) ownedWallets(owner Owner) *model.Builder[Wallet] {
	return model.Query[Wallet]().
		WhereEq("owner_type", owner.Type).
		WhereEq("owner_id", owner.ID).
		WhereIn("type", p.cfg.Wallets).
		Limit(len(p.cfg.Wallets))
}

func (p *PayPocket) sort(wallets []Wallet) {
	slices.SortStableFunc(wallets, func(a, b Wallet) int {
		return p.cfg.priority(a.Type) - p.cfg.priority(b.Type)
	})
}

// changeBalance locks the wallet, logs the change and applies it, the
// counterpart of the PHP package's incrementAndCreateLog and
// decrementAndCreateLog.
func (p *PayPocket) changeBalance(ctx context.Context, walletID int64, direction string, value numeric.Decimal, notes string, ip *netip.Addr) (WalletsLog, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (WalletsLog, error) {
		wallet, err := model.Query[Wallet]().WhereEq("id", walletID).LockForUpdate().First(ctx)
		if err != nil {
			return WalletsLog{}, err
		}

		from := wallet.Balance.Round(scale)
		to := from.Add(value)
		if direction == decrement {
			to = from.Sub(value)
		}

		log := WalletsLog{
			LoggableType: model.MorphName[Wallet](),
			LoggableID:   wallet.ID,
			WalletName:   wallet.Type,
			Value:        value,
			From:         from,
			To:           to.Round(scale),
			Type:         direction,
			Status:       "Done",
			IP:           ip,
			Reference:    new(p.cfg.reference()),
		}

		if notes != "" {
			log.Notes = &notes
		}

		if err := model.Create(ctx, &log); err != nil {
			return WalletsLog{}, err
		}

		if err := model.Update(ctx, &wallet, db.Values{"balance": log.To}); err != nil {
			return WalletsLog{}, err
		}

		err = event.Dispatch(ctx, TransactionCompleted{Type: direction, Value: value, Wallet: wallet, Log: log})

		return log, err
	})
}
