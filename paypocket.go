// Package paypocket is a multi-wallet Laravel Go package with transaction
// logging and payments.
//
// It is the Go port of the toneflix/laravel-pay-pocket PHP package. Install
// it with [New] in laravel.Options.Packages, run migrate, then deposit into
// and pay from any model with an int64 ID:
//
//	owner := paypocket.OwnerOf(&user)
//	_, err := paypocket.Deposit(r, owner, "wallet_main", numeric.MustParse("123.45"), "You sold pizza.")
//	logs, err := paypocket.Pay(r, owner, numeric.MustParse("100"), nil, "")
package paypocket

import (
	"context"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/str"

	"github.com/toneflix/laravel-pay-pocket-go/migrations"
)

// Config is the package's settings, the counterpart of the PHP package's
// config/pay-pocket.php and published WalletEnums.
type Config struct {
	// Wallets are the wallet types, highest payment priority first.
	// PAY_POCKET_WALLETS sets them as a comma separated list.
	Wallets []string
	// ReferencePrefix starts every log reference.
	// PAY_POCKET_REFERENCE_PREFIX sets it.
	ReferencePrefix string
	// ReferenceLength is the length of a reference's random part.
	// PAY_POCKET_REFERENCE_LENGTH sets it.
	ReferenceLength int
	// ReferenceGenerator, when set, makes the part of a reference after the
	// prefix in place of the random string.
	ReferenceGenerator func() string
}

// PayPocket is the wallet service and the package, the counterpart of the
// PHP package's PocketServices and its LaravelPayPocket facade. Install it
// with laravel.Options.Packages.
type PayPocket struct {
	configure []func(cfg *Config)
	cfg       Config
}

// New returns the package. Each configure function changes the settings
// that the package read from the environment.
func New(configure ...func(cfg *Config)) *PayPocket {
	return &PayPocket{configure: configure}
}

// Register installs the package in an application.
func (p *PayPocket) Register(app *laravel.Registrar) error {
	env := app.Env()
	p.cfg = Config{
		Wallets:         env.List("PAY_POCKET_WALLETS"),
		ReferencePrefix: env.String("PAY_POCKET_REFERENCE_PREFIX", ""),
		ReferenceLength: env.Int("PAY_POCKET_REFERENCE_LENGTH", 12),
	}

	if len(p.cfg.Wallets) == 0 {
		p.cfg.Wallets = []string{"wallet_main", "wallet_escrow"}
	}

	for _, change := range p.configure {
		change(&p.cfg)
	}

	app.Services(p)
	app.Migrations(migrations.All...)

	return nil
}

// From returns the PayPocket that ctx's application installed. It panics
// when the application didn't install the package.
func From(ctx context.Context) *PayPocket {
	return laravel.ServicesOf[*PayPocket](ctx)
}

// Config returns the package's settings.
func (p *PayPocket) Config() Config {
	return p.cfg
}

// HasWallet reports whether walletType is one of the configured wallets.
func (c Config) HasWallet(walletType string) bool {
	return slices.Contains(c.Wallets, walletType)
}

// priority is walletType's place in the payment order, where 0 pays first.
func (c Config) priority(walletType string) int {
	if i := slices.Index(c.Wallets, walletType); i >= 0 {
		return i
	}

	return len(c.Wallets)
}

// reference returns a new log reference.
func (c Config) reference() string {
	if c.ReferenceGenerator != nil {
		return c.ReferencePrefix + c.ReferenceGenerator()
	}

	return c.ReferencePrefix + str.Random(c.ReferenceLength)
}
