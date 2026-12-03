package paypocket

import (
	"net/netip"
	"time"

	"go.laravel.com/numeric"
)

// Wallet is one wallet of an owner, holding the balance of one wallet type.
type Wallet struct {
	ID        int64           `json:"id"`
	OwnerType string          `json:"owner_type"`
	OwnerID   int64           `json:"owner_id"`
	Type      string          `json:"type"`
	Balance   numeric.Decimal `json:"balance" db:",default"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// HasBalance reports whether the balance is more than zero.
func (w Wallet) HasBalance() bool {
	return w.Balance.Sign() > 0
}

// WalletsLog is a record of one change to a wallet's balance.
type WalletsLog struct {
	ID           int64           `json:"id"`
	LoggableType string          `json:"loggable_type"`
	LoggableID   int64           `json:"loggable_id"`
	WalletName   string          `json:"wallet_name"`
	Value        numeric.Decimal `json:"value"`
	From         numeric.Decimal `json:"from"`
	To           numeric.Decimal `json:"to"`
	Type         string          `json:"type"`
	Status       string          `json:"status" db:",default"`
	Notes        *string         `json:"notes"`
	IP           *netip.Addr     `json:"ip"`
	Reference    *string         `json:"reference"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// TableName names the log table, which isn't the plural of the struct's name.
func (WalletsLog) TableName() string {
	return "wallets_logs"
}

// TransactionCompleted is dispatched after a wallet's balance changes.
// Inside a transaction, its listeners wait for the commit.
type TransactionCompleted struct {
	// Type is "inc" for a deposit and "dec" for a payment.
	Type   string
	Value  numeric.Decimal
	Wallet Wallet
	Log    WalletsLog
}
