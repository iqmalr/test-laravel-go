package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("category_id").Index()
		table.Decimal("price", 10, 2)
		table.Timestamps()
	})
}
