package paypocket

import (
	"context"

	"go.laravel.com/numeric"
)

// Deposit deposits into owner's wallet with the PayPocket that ctx's
// application installed. See [PayPocket.Deposit].
func Deposit(ctx context.Context, owner Owner, walletType string, amount numeric.Decimal, notes string) (bool, error) {
	return From(ctx).Deposit(ctx, owner, walletType, amount, notes)
}

// Pay pays from owner's wallets with the PayPocket that ctx's application
// installed. See [PayPocket.Pay].
func Pay(ctx context.Context, owner Owner, orderValue numeric.Decimal, allowedWallets []string, notes string) ([]WalletsLog, error) {
	return From(ctx).Pay(ctx, owner, orderValue, allowedWallets, notes)
}

// WalletBalance returns owner's total balance, getWalletBalance in PHP. See
// [PayPocket.CheckBalance].
func WalletBalance(ctx context.Context, owner Owner) (numeric.Decimal, error) {
	return From(ctx).CheckBalance(ctx, owner)
}

// WalletBalanceByType returns the balance of owner's wallet of walletType.
// See [PayPocket.WalletBalanceByType].
func WalletBalanceByType(ctx context.Context, owner Owner, walletType string) (numeric.Decimal, error) {
	return From(ctx).WalletBalanceByType(ctx, owner, walletType)
}

// HasSufficientBalance reports whether owner's total balance covers value.
// See [PayPocket.HasSufficientBalance].
func HasSufficientBalance(ctx context.Context, owner Owner, value numeric.Decimal) (bool, error) {
	return From(ctx).HasSufficientBalance(ctx, owner, value)
}

// Wallets returns owner's wallets in priority order. See
// [PayPocket.Wallets].
func Wallets(ctx context.Context, owner Owner) ([]Wallet, error) {
	return From(ctx).Wallets(ctx, owner)
}
