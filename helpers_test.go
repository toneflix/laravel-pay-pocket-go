package paypocket_test

import (
	"context"
	"os"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/schema"

	paypocket "github.com/toneflix/laravel-pay-pocket-go"
)

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var userMigrations = []db.Migration{
	{Name: "2023_01_01_000000_create_users_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "users", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.Timestamps()
		})
	}},
}

// databaseURL is TEST_DATABASE_URL when it's set and an in-memory SQLite
// database otherwise.
func databaseURL() string {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		return url
	}

	return "sqlite::memory:"
}

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"DATABASE_URL": databaseURL()}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver, mysql.Driver},
		Packages:   []laravel.Package{paypocket.New()},
		Migrations: userMigrations,
	}, with...)
}

func newUser(t testing.TB, ctx context.Context, name string) paypocket.Owner {
	t.Helper()

	user := User{Name: name}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}

	return paypocket.OwnerOf(&user)
}

func dec(value string) numeric.Decimal {
	return numeric.MustParse(value)
}

func must[T any](t testing.TB) func(T, error) T {
	return func(value T, err error) T {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}

		return value
	}
}

func assertDecimal(t testing.TB, got numeric.Decimal, want string) {
	t.Helper()

	if !got.Equal(dec(want)) {
		t.Fatalf("got %s, want %s", got, want)
	}
}
