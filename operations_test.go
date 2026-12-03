package paypocket_test

import (
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"

	paypocket "github.com/toneflix/laravel-pay-pocket-go"
)

func TestAUserCanDepositFunds(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	if ok := must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("234.56"), "")); !ok {
		t.Fatal("expected the deposit to succeed")
	}

	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_escrow")), "234.56")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, user)), "234.56")
}

func TestAUserCanDepositTwice(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("234.56"), ""))
	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("789.12"), ""))

	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_escrow")), "1023.68")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, user)), "1023.68")

	if wallets := must[[]paypocket.Wallet](t)(paypocket.Wallets(ctx, user)); len(wallets) != 1 {
		t.Fatalf("expected one wallet, got %d", len(wallets))
	}
}

func TestAUserCanPayAnOrder(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("234.56"), ""))
	must[[]paypocket.WalletsLog](t)(paypocket.Pay(ctx, user, dec("100.16"), nil, ""))

	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_escrow")), "134.40")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, user)), "134.40")
}

func TestTheHighestPriorityWalletIsChargedFirst(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("100.12"), ""))
	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("234.11"), ""))
	must[[]paypocket.WalletsLog](t)(paypocket.Pay(ctx, user, dec("100"), nil, ""))

	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_main")), "134.11")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_escrow")), "100.12")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, user)), "234.23")
}

func TestAPaymentSpillsOverIntoTheNextWallet(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("234.11"), ""))
	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("100.12"), ""))

	logs := must[[]paypocket.WalletsLog](t)(paypocket.Pay(ctx, user, dec("334.11"), nil, ""))
	if len(logs) != 2 {
		t.Fatalf("expected two logs, got %d", len(logs))
	}

	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_main")), "0")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_escrow")), "0.12")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, user)), "0.12")
}

func TestNotesAreLoggedOnDepositsAndPayments(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("234.56"), "You sold pizza."))
	must[[]paypocket.WalletsLog](t)(paypocket.Pay(ctx, user, dec("234.56"), []string{"wallet_escrow"}, "Order #12"))

	for _, notes := range []string{"You sold pizza.", "Order #12"} {
		found := must[bool](t)(model.Query[paypocket.WalletsLog]().WhereEq("notes", notes).Exists(ctx))
		if !found {
			t.Fatalf("no log has the notes %q", notes)
		}
	}
}

func TestEveryLogHasAReferenceAndTheBalancesAroundIt(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("50"), ""))
	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("25.50"), ""))

	log := must[paypocket.WalletsLog](t)(model.Query[paypocket.WalletsLog]().OrderByDesc("id").First(ctx))

	if log.Reference == nil || len(*log.Reference) != 12 {
		t.Fatalf("expected a 12 character reference, got %v", log.Reference)
	}

	if log.Status != "Done" || log.Type != "inc" || log.WalletName != "wallet_main" || log.IP != nil || log.Notes != nil {
		t.Fatalf("unexpected log %+v", log)
	}

	assertDecimal(t, log.From, "50")
	assertDecimal(t, log.To, "75.50")
}

func TestAPaymentReturnsItsLogs(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("234.56"), ""))

	logs := must[[]paypocket.WalletsLog](t)(paypocket.Pay(ctx, user, dec("100.16"), nil, ""))

	total := dec("0")
	for _, log := range logs {
		total = total.Add(log.Value)

		if log.Type != "dec" {
			t.Fatalf("expected a dec log, got %q", log.Type)
		}
	}

	assertDecimal(t, total, "100.16")
}

func TestOnlyTheAllowedWalletsAreCharged(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("100"), ""))
	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("234.56"), ""))

	logs := must[[]paypocket.WalletsLog](t)(paypocket.Pay(ctx, user, dec("234.56"), []string{"wallet_escrow"}, ""))
	if len(logs) != 1 || logs[0].WalletName != "wallet_escrow" {
		t.Fatalf("expected one escrow log, got %+v", logs)
	}

	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_main")), "100")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_escrow")), "0")
}

func TestWalletsBelongToTheirOwner(t *testing.T) {
	ctx := newApp(t).Context()
	taylor := newUser(t, ctx, "Taylor")
	abigail := newUser(t, ctx, "Abigail")

	must[bool](t)(paypocket.Deposit(ctx, taylor, "wallet_main", dec("10"), ""))
	must[bool](t)(paypocket.Deposit(ctx, abigail, "wallet_main", dec("20"), ""))

	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, taylor)), "10")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, abigail)), "20")

	if taylor.Type != "user" {
		t.Fatalf("expected the owner type user, got %q", taylor.Type)
	}
}

func TestTheServiceWorksWithAnOwnerThatIsntAModel(t *testing.T) {
	ctx := newApp(t).Context()
	team := paypocket.Owner{Type: "team", ID: 7}
	pocket := paypocket.From(ctx)

	must[bool](t)(pocket.Deposit(ctx, team, "wallet_main", dec("40"), ""))
	must[[]paypocket.WalletsLog](t)(pocket.Pay(ctx, team, dec("15"), nil, ""))

	assertDecimal(t, must[numeric.Decimal](t)(pocket.CheckBalance(ctx, team)), "25")

	wallet := must[[]paypocket.Wallet](t)(pocket.Wallets(ctx, team))[0]
	logs := must[*pagination.Paginator[paypocket.WalletsLog]](t)(pocket.Logs(ctx, wallet, pagination.Page{Number: 1, Size: 10}))

	if items := logs.Items(); len(items) != 2 || items[0].Type != "dec" {
		t.Fatalf("expected the payment log first, got %+v", items)
	}
}
