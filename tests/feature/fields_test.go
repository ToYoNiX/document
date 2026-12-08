package feature_test

// Form fields and columns that many tests post or assert on.
const (
	fieldBaseRevisionID = "base_revision_id"
	fieldBody           = "body"
	fieldDeactivatedAt  = "deactivated_at"
	fieldDeletedAt      = "deleted_at"
	fieldDocumentID     = "document_id"
	fieldEmail          = "email"
	fieldExpiry         = "expiry"
	fieldName           = "name"
	fieldParentID       = "parent_id"
	fieldPassword       = "password"
	fieldTags           = "tags[]"
	fieldTitle          = "title"
	fieldUserID         = "user_id"
)

// factoryPassword is the password factories.User gives every user.
const factoryPassword = "password"

// newPassword is long enough to pass validation for a new account.
const newPassword = "password123"
