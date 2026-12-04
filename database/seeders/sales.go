package seeders

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
)

const digits = "(SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 " +
	"UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9)"

// Same deterministic SQL as the PHP and Rust seeders: all three stacks share one dataset.
func sales(ctx context.Context) error {
	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Admin"
		user.Email = "admin@example.com"
		user.Password = password
		user.Role = "admin"
	})
	if err != nil {
		return err
	}

	for _, query := range []string{
		fmt.Sprintf(`INSERT INTO products (id, name, category_id, price, created_at, updated_at)
			SELECT id, CONCAT('Product ', id), 1 + id %% 10, 5 + (id %% 500) / 10, NOW(), NOW()
			FROM (%s) n`, numbers(5)),
		fmt.Sprintf(`INSERT INTO orders (id, region_id, ordered_on, created_at, updated_at)
			SELECT id, 1 + id %% 8, DATE_ADD('2026-01-01', INTERVAL id %% 330 DAY), NOW(), NOW()
			FROM (%s) n WHERE id <= 500000`, numbers(6)),
		`INSERT INTO order_items (order_id, product_id, quantity, unit_price)
			SELECT o.id, 1 + (o.id * 7 + k.n * 13) % 100000, 1 + (o.id + k.n) % 5, 5 + (o.id % 500) / 10
			FROM orders o, (SELECT 0 n UNION SELECT 1) k`,
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			return err
		}
	}

	return nil
}

// numbers builds 1..10^places by cross-joining digit tables.
func numbers(places int) string {
	var tables, value []string
	for i := range places {
		tables = append(tables, fmt.Sprintf("%s d%d", digits, i))
		value = append(value, fmt.Sprintf("d%d.n * %d", i, pow10(i)))
	}

	return "SELECT " + strings.Join(value, " + ") + " + 1 AS id FROM " + strings.Join(tables, ", ")
}

func pow10(n int) int {
	result := 1
	for range n {
		result *= 10
	}

	return result
}
