// Package migrations changes the database schema, one forward-only step at a time.
package migrations

import "go.laravel.com/db"

// All lists every migration in the order it runs.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_085001_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_06_085104_create_tags_table", Run: createTagsTable},
	{Name: "2026_12_06_085134_create_documents_table", Run: createDocumentsTable},
	{Name: "2026_12_06_085158_create_document_tag_table", Run: createDocumentTagTable},
	{Name: "2026_12_06_085225_create_comments_table", Run: createCommentsTable},
	{Name: "2026_12_06_103009_create_document_revisions_table", Run: createDocumentRevisionsTable},
	{Name: "2026_12_06_103013_create_document_user_table", Run: createDocumentUserTable},
	{Name: "2026_12_06_103016_add_lifecycle_columns", Run: addLifecycleColumns},
	{Name: "2026_12_06_103230_drop_content_from_documents_table", Run: dropContentFromDocumentsTable},
	{Name: "2026_12_08_100000_create_access_tokens_table", Run: createAccessTokensTable},
}
