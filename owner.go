package paypocket

import (
	"fmt"
	"reflect"

	"go.laravel.com/model"
)

// Owner is the owner of a set of wallets, stored in the wallets'
// owner_type and owner_id columns.
type Owner struct {
	Type string
	ID   int64
}

// OwnerOf returns the owner for a model with an integer ID, stored under
// the model's morph name (user for User).
func OwnerOf[T any](m *T) Owner {
	field, err := model.KeyField(reflect.TypeFor[T]())
	if err != nil {
		panic(fmt.Sprintf("paypocket: %v", err))
	}

	key := reflect.ValueOf(m).Elem().FieldByIndex(field.Index)
	if !key.CanInt() {
		panic(fmt.Sprintf("paypocket: a wallet owner needs an integer ID, but %s has a %s", field.Type, key.Kind()))
	}

	return Owner{Type: model.MorphName[T](), ID: key.Int()}
}
