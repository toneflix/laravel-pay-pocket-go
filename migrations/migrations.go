// Package migrations holds the wallets and wallets_logs tables, which the
// package registers with the application's migrations.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// All lists the package's migrations in the order they run.
var All = []db.Migration{
	{Name: "2023_11_30_000001_create_wallets_table", Run: createWalletsTable},
	{Name: "2023_11_30_000002_create_wallets_logs_table", Run: createWalletsLogsTable},
}

func createWalletsTable(ctx context.Context) error {
	return schema.Create(ctx, "wallets", func(table *schema.Blueprint) {
		table.ID()
		table.Morphs("owner")
		table.String("type").Length(20)
		table.Decimal("balance", 16, 2).Default(0)
		table.Timestamps()

		table.Unique("owner_type", "owner_id", "type")
	})
}

func createWalletsLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "wallets_logs", func(table *schema.Blueprint) {
		table.ID()
		table.Morphs("loggable")
		table.String("wallet_name")
		table.Decimal("value", 16, 2)
		table.Decimal("from", 16, 2)
		table.Decimal("to", 16, 2)
		table.String("type")
		table.String("status").Default("Pending")
		table.String("notes").Nullable()
		table.IPAddress("ip").Nullable()
		table.String("reference").Nullable()
		table.Timestamps()
	})
}
