package paypocket

import "net/http"

// Error is a wallet operation that can't go ahead. Match it with errors.Is
// and one of the Err variables, which mirror the PHP package's exceptions.
type Error struct {
	kind    *Error
	message string
	status  int
}

var (
	// ErrInsufficientBalance is returned when the wallets can't cover a
	// payment (InsufficientBalanceException in PHP).
	ErrInsufficientBalance = &Error{message: "Insufficient balance to cover the order", status: http.StatusPaymentRequired}
	// ErrInvalidDeposit is kept for parity with InvalidDepositException.
	ErrInvalidDeposit = &Error{message: "Invalid deposit operation", status: http.StatusUnprocessableEntity}
	// ErrInvalidValue is returned for a deposit of zero or less
	// (InvalidValueException in PHP).
	ErrInvalidValue = &Error{message: "Invalid value to deposit", status: http.StatusUnprocessableEntity}
	// ErrInvalidWalletType is returned for a wallet type that isn't configured
	// (InvalidWalletTypeException in PHP).
	ErrInvalidWalletType = &Error{message: "Invalid wallet type", status: http.StatusUnprocessableEntity}
	// ErrWalletNotFound is returned when the owner has no wallet of the type
	// (WalletNotFoundException in PHP).
	ErrWalletNotFound = &Error{message: "Wallet not found", status: http.StatusNotFound}
)

func newError(kind *Error, message string) *Error {
	return &Error{kind: kind, message: message, status: kind.status}
}

func (e *Error) Error() string {
	return e.message
}

// StatusCode is the HTTP status a handler responds with when it fails with
// the error.
func (e *Error) StatusCode() int {
	return e.status
}

// Is matches the Err variable the error was made from.
func (e *Error) Is(target error) bool {
	return e == target || (e.kind != nil && e.kind == target)
}
