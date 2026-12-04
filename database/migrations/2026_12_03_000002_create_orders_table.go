package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("region_id")
		table.Date("ordered_on")
		table.Timestamps()
		table.Index("ordered_on", "region_id")
	})
}
