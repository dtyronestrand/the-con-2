package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_29_155915_add_foreign_keys_to_users_table", Run: addForeignKeysToUsersTable},
	{Name: "2026_12_29_161013_create_tasks_table", Run: createTasksTable},
	{Name: "2026_12_29_224928_create_tags_table", Run: createTagsTable},
	{Name: "2026_12_29_225852_create_notes_table", Run: createNotesTable},
	{Name: "2026_12_29_230024_create_note_tag_table", Run: createNoteTagTable},
	{Name: "2026_12_29_233800_create_sub_tasks_table", Run: createSubTasksTable},
	{Name: "2026_12_29_233801_create_attachments_table", Run: createAttachmentsTable},
	{Name: "2026_12_30_002716_create_services_table", Run: createServicesTable},
	{Name: "2026_12_30_002733_create_categories_table", Run: createCategoriesTable},
}
