package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLinksTable(ctx context.Context) error {
	return schema.Create(ctx, "links", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(32).Unique()
		table.String("url").Length(2048)
		table.Timestamps()
	})
}
