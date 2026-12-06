package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addIsAdminToUsersTable flags accounts that may manage other accounts.
// There is no self-registration, so admins are the only way users get created.
func addIsAdminToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
	})
}
