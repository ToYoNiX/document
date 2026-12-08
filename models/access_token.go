package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

// AccessToken lets an agent act as its owner, within the permissions granted.
type AccessToken struct {
	ID          int64                 `json:"id"`
	UserID      int64                 `json:"user_id"`
	Name        string                `json:"name"`
	TokenHash   string                `json:"-"`
	Permissions db.JSON[[]Permission] `json:"permissions"`
	ExpiresAt   *time.Time            `json:"expires_at"`
	LastUsedAt  *time.Time            `json:"last_used_at"`
	RevokedAt   *time.Time            `json:"revoked_at"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`

	// Usable is IsUsable at the time the token list was loaded, for the page.
	Usable bool `json:"usable" db:"-"`
}

// IsUsable reports whether the token is neither revoked nor expired at now.
func (t *AccessToken) IsUsable(now time.Time) bool {
	return t.RevokedAt == nil && (t.ExpiresAt == nil || now.Before(*t.ExpiresAt))
}

// Grants reports whether the token allows permission. A nil token, as for
// people in a browser, grants nothing.
func (t *AccessToken) Grants(permission Permission) bool {
	return t != nil && slices.Contains(t.Permissions.V, permission)
}

// Permission is something a token's owner lets their agent do on their
// behalf. It never widens what the owner may do: the usual policies still run.
type Permission string

// The permissions a token can grant.
const (
	DocumentsRead   Permission = "documents:read"
	DocumentsCreate Permission = "documents:create"
	DocumentsUpdate Permission = "documents:update"
	DocumentsDelete Permission = "documents:delete"
	CommentsCreate  Permission = "comments:create"
	CommentsUpdate  Permission = "comments:update"
	CommentsDelete  Permission = "comments:delete"
	CoAuthorsManage Permission = "co-authors:manage"
	UsersManage     Permission = "users:manage"
)

// PermissionOption describes a permission on the token form.
type PermissionOption struct {
	Permission  Permission `json:"permission"`
	Label       string     `json:"label"`
	Description string     `json:"description"`
	AdminOnly   bool       `json:"admin_only"`
}

// PermissionOptions lists every permission a token can carry.
var PermissionOptions = []PermissionOption{
	{Permission: DocumentsRead, Label: "Read documents", Description: "List and read documents, their comments, and their history."},
	{Permission: DocumentsCreate, Label: "Create documents", Description: "Write new documents as you."},
	{Permission: DocumentsUpdate, Label: "Edit documents", Description: "Save new revisions of documents you author or co-author."},
	{Permission: CommentsCreate, Label: "Write comments", Description: "Comment and reply as you."},
	{Permission: CommentsUpdate, Label: "Edit comments", Description: "Edit your own comments."},
	{Permission: CoAuthorsManage, Label: "Manage co-authors", Description: "Add and remove co-authors on documents you wrote."},
	{Permission: DocumentsDelete, Label: "Delete documents", Description: "Delete any document.", AdminOnly: true},
	{Permission: CommentsDelete, Label: "Delete comments", Description: "Delete any comment, keeping its replies.", AdminOnly: true},
	{Permission: UsersManage, Label: "Manage users", Description: "Create, deactivate, and reactivate accounts.", AdminOnly: true},
}

// PermissionsFor lists what user may hand to a token: only what they can do
// themselves.
func PermissionsFor(user *User) []PermissionOption {
	return slices.DeleteFunc(slices.Clone(PermissionOptions), func(option PermissionOption) bool {
		return option.AdminOnly && !user.IsAdmin
	})
}

// RevokeAccessToken hides other people's tokens entirely.
func RevokeAccessToken(token *AccessToken) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != token.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
