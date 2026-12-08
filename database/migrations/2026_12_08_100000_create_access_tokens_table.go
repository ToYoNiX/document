package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAccessTokensTable stores the tokens people give their MCP agents. Only
// a SHA-256 hash of each token is kept, so a leaked database leaks no working
// tokens. Like everything else, tokens are revoked rather than deleted.
func createAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "access_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained()
		table.String("name")
		table.String("token_hash").Unique()
		table.JSON("permissions")
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
		table.Index("user_id")
	})
}
