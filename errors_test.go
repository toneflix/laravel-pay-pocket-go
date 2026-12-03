package paypocket_test

import (
	"errors"
	"net/http"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	paypocket "github.com/toneflix/laravel-pay-pocket-go"
)

func assertError(t testing.TB, err, want error) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Fatalf("expected %v, got %v", want, err)
	}
}

func TestDepositingZeroOrLessIsAnInvalidValue(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	for _, amount := range []string{"0", "-1"} {
		_, err := paypocket.Deposit(ctx, user, "wallet_main", dec(amount), "")

		assertError(t, err, paypocket.ErrInvalidValue)
	}
}

func TestDepositingIntoAnUnknownWalletIsAnInvalidWalletType(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("100"), ""))

	_, err := paypocket.Deposit(ctx, user, "wallet_invalid", dec("100"), "")

	assertError(t, err, paypocket.ErrInvalidWalletType)
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, user)), "100")
}

func TestPayingMoreThanTheBalanceIsInsufficientBalance(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("234.56"), ""))

	_, err := paypocket.Pay(ctx, user, dec("234.57"), nil, "")

	assertError(t, err, paypocket.ErrInsufficientBalance)
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalance(ctx, user)), "234.56")
}

func TestAPaymentTheAllowedWalletsCantCoverChargesNothing(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("100"), ""))
	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("50"), ""))

	_, err := paypocket.Pay(ctx, user, dec("120"), []string{"wallet_main"}, "")

	assertError(t, err, paypocket.ErrInsufficientBalance)
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_main")), "100")
	assertDecimal(t, must[numeric.Decimal](t)(paypocket.WalletBalanceByType(ctx, user, "wallet_escrow")), "50")

	payments := must[int](t)(model.Query[paypocket.WalletsLog]().WhereEq("type", "dec").Count(ctx))
	if payments != 0 {
		t.Fatalf("expected no payment logs, got %d", payments)
	}
}

func TestAMissingWalletIsWalletNotFound(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	_, err := paypocket.WalletBalanceByType(ctx, user, "wallet_escrow")

	assertError(t, err, paypocket.ErrWalletNotFound)
}

func TestAskingForAnUnknownWalletIsAnInvalidWalletType(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")

	_, err := paypocket.WalletBalanceByType(ctx, user, "wallet_invalid")

	assertError(t, err, paypocket.ErrInvalidWalletType)

	if err.Error() != "Invalid wallet type 'wallet_invalid'." {
		t.Fatalf("unexpected message %q", err)
	}
}

func TestErrorsCarryHTTPStatuses(t *testing.T) {
	statuses := map[*paypocket.Error]int{
		paypocket.ErrInsufficientBalance: http.StatusPaymentRequired,
		paypocket.ErrInvalidValue:        http.StatusUnprocessableEntity,
		paypocket.ErrInvalidWalletType:   http.StatusUnprocessableEntity,
		paypocket.ErrWalletNotFound:      http.StatusNotFound,
	}

	for err, status := range statuses {
		if err.StatusCode() != status {
			t.Fatalf("%v: expected %d, got %d", err, status, err.StatusCode())
		}
	}

	if errors.Is(paypocket.ErrInvalidValue, paypocket.ErrInvalidWalletType) {
		t.Fatal("different errors shouldn't match")
	}
}
