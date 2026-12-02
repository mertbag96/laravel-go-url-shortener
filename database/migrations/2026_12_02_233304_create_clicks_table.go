package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createClicksTable(ctx context.Context) error {
	return schema.Create(ctx, "clicks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("link_id").Constrained().CascadeOnDelete()
		table.String("referrer_host").Nullable()
		table.String("user_agent").Length(512).Nullable()
		table.Timestamp("created_at")

		table.Index("link_id", "created_at")
	})
}
