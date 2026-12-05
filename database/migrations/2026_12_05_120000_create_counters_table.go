package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCountersTable(ctx context.Context) error {
	return schema.Create(ctx, "counters", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.BigInteger("value").Default(0)
		table.Timestamps()
	})
}
