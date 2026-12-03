# Laravel Pay Pocket for Go

[![Tests](https://github.com/toneflix/laravel-pay-pocket-go/actions/workflows/tests.yml/badge.svg)](https://github.com/toneflix/laravel-pay-pocket-go/actions/workflows/tests.yml)

A multi-wallet package for [Laravel Go](https://go.laravel.com) with transaction logging and payments. It's the Go port of the PHP package [`toneflix/laravel-pay-pocket`](https://github.com/toneflix/laravel-pay-pocket), and it keeps that package's tables, wallet priority and operations.

This package doesn't take payments from payment platforms. It manages virtual money: deposits into wallets, and payments out of them.

## Installation

```shell
go get github.com/toneflix/laravel-pay-pocket-go
```

Add the package to `Packages` in `bootstrap/app.go`:

```go
import paypocket "github.com/toneflix/laravel-pay-pocket-go"

Packages: []laravel.Package{paypocket.New()},
```

Then run the migrations. The package registers the `wallets` and `wallets_logs` tables with your application's migrations:

```shell
laravel migrate
```

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `PAY_POCKET_WALLETS` | `wallet_main,wallet_escrow` | The wallet types, highest payment priority first |
| `PAY_POCKET_REFERENCE_PREFIX` | empty | The prefix of every log reference |
| `PAY_POCKET_REFERENCE_LENGTH` | `12` | The length of the random part of a log reference |

You can also change the settings in code, including a generator for references:

```go
paypocket.New(func(cfg *paypocket.Config) {
	cfg.Wallets = []string{"wallet_main", "wallet_bonus"}
	cfg.ReferenceGenerator = func() string { return uuid.NewString() }
})
```

### Wallet priority

The order of `PAY_POCKET_WALLETS` decides which wallet pays first. With `wallet_main` holding 10 and `wallet_escrow` holding 20, a payment of 15 takes all 10 from `wallet_main` and the other 5 from `wallet_escrow`.

## Usage

Every model with an integer `ID` owns wallets. `paypocket.OwnerOf` turns a model into the owner that each operation takes:

```go
owner := paypocket.OwnerOf(&user)

// Deposit into a wallet, with optional notes for the log ("" for none).
_, err := paypocket.Deposit(r, owner, "wallet_main", numeric.MustParse("123.45"), "You sold pizza.")

// Pay from any wallet, in priority order. Returns a log for each wallet it charged.
logs, err := paypocket.Pay(r, owner, numeric.MustParse("100"), nil, "Order #12")

// Pay only from the wallets you name.
_, err = paypocket.Pay(r, owner, numeric.MustParse("20"), []string{"wallet_escrow"}, "")

// Balances.
total, err := paypocket.WalletBalance(r, owner)
main, err := paypocket.WalletBalanceByType(r, owner, "wallet_main")
enough, err := paypocket.HasSufficientBalance(r, owner, numeric.MustParse("50"))
```

The same operations are methods on the `*PayPocket` service, the counterpart of the PHP facade, which `paypocket.From(ctx)` returns. It also lists a wallet's logs one page at a time, newest first:

```go
pocket := paypocket.From(r)

wallets, err := pocket.Wallets(r, owner)
logs, err := pocket.Logs(r, wallets[0], r.Page(25))
```

An owner that isn't a model can use `paypocket.Owner{Type: "team", ID: 7}`.

### Errors

A failed check returns a `*paypocket.Error`. Match it with `errors.Is`, and a handler that passes it to `web.Fail` responds with the status in brackets:

| Error | PHP exception | When |
| --- | --- | --- |
| `ErrInsufficientBalance` (402) | `InsufficientBalanceException` | The wallets can't cover a payment |
| `ErrInvalidValue` (422) | `InvalidValueException` | A deposit of zero or less |
| `ErrInvalidWalletType` (422) | `InvalidWalletTypeException` | A wallet type that isn't configured |
| `ErrInvalidDeposit` (422) | `InvalidDepositException` | Kept for parity, not returned today |
| `ErrWalletNotFound` (404) | `WalletNotFoundException` | The owner has no wallet of that type yet |

### Events

Every balance change dispatches `paypocket.TransactionCompleted`, with the direction (`inc` or `dec`), the value, the wallet and its log. Its listeners wait until the transaction commits, and a failed payment dispatches nothing.

### Transactions

Each deposit and payment runs in a database transaction and locks the wallet rows it changes, so a payment that its wallets can't cover changes nothing. Called with a context that's already in a transaction, an operation joins it as a savepoint.

### Client IP

When you pass a handler's request as the context, the logs store the client's IP in `ip`. Outside a request, such as in a queued job, `ip` is empty unless you pass `paypocket.WithClientIP(ctx, ip)`.

## Differences from the PHP package

- Wallet types come from configuration (`PAY_POCKET_WALLETS`) instead of a published `WalletEnums` enum. Their order is still the payment priority.
- Payments follow that priority order. The PHP package documents it but reads the wallets in table order.
- Go has no traits, so the `ManagesWallet` methods are package functions that take the owner, such as `paypocket.Deposit(ctx, owner, ...)`.
- `owner_type` and `loggable_type` store morph names (`user`, `wallet`) instead of PHP class names. Owners need an integer ID.
- Balances and amounts are exact `numeric.Decimal` values, not floats, and the sufficiency check compares them exactly. The PHP package compares whole numbers.
- `wallets` has a unique index on the owner and the type, so concurrent first deposits can't create two wallets of the same type.
- `wallets_logs.ip` is nullable, since there's no request outside HTTP handlers. The `notes` and `reference` columns are part of the first migration instead of a later one.
- References come from a prefix plus a random string or a generator function, instead of a configured class and static method.
- The empty `laravel-pay-pocket` console command and the package views aren't ported.

## Testing

```shell
go test ./...
```

The tests use an in-memory SQLite database. Set `TEST_DATABASE_URL` to run them on PostgreSQL or MySQL:

```shell
TEST_DATABASE_URL=postgres://postgres@127.0.0.1/pay_pocket go test ./...
```

## Releasing

Go modules are released by their tags, so push a tag such as `v0.1.0` and `go get` picks it up.

## License

The MIT License (MIT). See [LICENSE.md](LICENSE.md).
