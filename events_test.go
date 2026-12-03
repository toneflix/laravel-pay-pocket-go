package paypocket_test

import (
	"testing"

	"go.laravel.com/eventtest"

	paypocket "github.com/toneflix/laravel-pay-pocket-go"
)

func TestEachBalanceChangeDispatchesTransactionCompleted(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	user := newUser(t, ctx, "Taylor")
	dispatched := eventtest.New(client, eventtest.Only(paypocket.TransactionCompleted{}))

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("60"), ""))
	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_escrow", dec("40"), ""))
	must[[]paypocket.WalletsLog](t)(paypocket.Pay(ctx, user, dec("80"), nil, ""))

	dispatched.AssertDispatchedTimes[paypocket.TransactionCompleted](4)
	dispatched.AssertDispatched(func(e paypocket.TransactionCompleted) bool {
		return e.Type == "dec" && e.Wallet.Type == "wallet_escrow" && e.Value.Equal(dec("20")) && e.Log.To.Equal(dec("20"))
	})
}

func TestAFailedPaymentDispatchesNothing(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	user := newUser(t, ctx, "Taylor")

	must[bool](t)(paypocket.Deposit(ctx, user, "wallet_main", dec("10"), ""))

	dispatched := eventtest.New(client, eventtest.Only(paypocket.TransactionCompleted{}))

	if _, err := paypocket.Pay(ctx, user, dec("20"), nil, ""); err == nil {
		t.Fatal("expected the payment to fail")
	}

	dispatched.AssertNotDispatched[paypocket.TransactionCompleted]()
}
