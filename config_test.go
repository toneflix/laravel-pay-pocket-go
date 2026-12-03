package paypocket_test

import (
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	paypocket "github.com/toneflix/laravel-pay-pocket-go"
)

func withPackage(pocket *paypocket.PayPocket) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Packages = []laravel.Package{pocket}
	})
}

func TestTheDefaultWalletsAreMainThenEscrow(t *testing.T) {
	cfg := paypocket.From(newApp(t).Context()).Config()

	if !slices.Equal(cfg.Wallets, []string{"wallet_main", "wallet_escrow"}) || cfg.ReferenceLength != 12 || cfg.ReferencePrefix != "" {
		t.Fatalf("unexpected config %+v", cfg)
	}
}

func TestTheWalletsAndTheirOrderComeFromTheEnvironment(t *testing.T) {
	ctx := newApp(t, laraveltest.Env(map[string]string{"PAY_POCKET_WALLETS": "wallet_bonus, wallet_main"})).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("10"), ""))
	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_bonus", dec("10"), ""))
	must[[]paypocket.WalletsLog](t)(paypocket.Pay(ctx, user, dec("15"), nil, ""))

	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_bonus")), "0")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_main")), "5")

	if _, err := paypocket.Deposit(ctx, user, "wallet_escrow", dec("1"), ""); err == nil {
		t.Fatal("expected wallet_escrow to be unknown")
	}
}

func TestReferencesUseTheConfiguredPrefixAndGenerator(t *testing.T) {
	pocket := paypocket.New(func(cfg *paypocket.Config) {
		cfg.ReferenceGenerator = func() string { return "fixed" }
	})
	ctx := newApp(t,
		laraveltest.Env(map[string]string{"PAY_POCKET_REFERENCE_PREFIX": "PP-"}),
		withPackage(pocket),
	).Context()

	must[bool](t)(paypocket.Deposit(ctx, newUser(t, ctx, "Taylor"), "wallet_main", dec("1"), ""))

	log := must[paypocket.WalletsLog](t)(model.Query[paypocket.WalletsLog]().First(ctx))
	if log.Reference == nil || *log.Reference != "PP-fixed" {
		t.Fatalf("expected PP-fixed, got %v", log.Reference)
	}
}

func TestTheReferenceLengthComesFromTheEnvironment(t *testing.T) {
	ctx := newApp(t, laraveltest.Env(map[string]string{"PAY_POCKET_REFERENCE_LENGTH": "20"})).Context()

	must[bool](t)(paypocket.Deposit(ctx, newUser(t, ctx, "Taylor"), "wallet_main", dec("1"), ""))

	log := must[paypocket.WalletsLog](t)(model.Query[paypocket.WalletsLog]().First(ctx))
	if log.Reference == nil || len(*log.Reference) != 20 {
		t.Fatalf("expected a 20 character reference, got %v", log.Reference)
	}
}
