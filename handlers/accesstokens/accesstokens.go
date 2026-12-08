// Package accesstokens lets people manage the tokens their agents use, and
// authenticates agents by them.
package accesstokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// NewToken names a token and picks what it grants and when it expires.
type NewToken struct {
	Name        string              `json:"name"`
	Permissions []models.Permission `json:"permissions"`
	Expiry      string              `json:"expiry"`
}

// Rules only lets people grant what they can do themselves.
func (f *NewToken) Rules(r *web.Request) (validation.Rules, error) {
	options, err := models.GrantablePermissions(r)
	if err != nil {
		return validation.Rules{}, err
	}
	grantable := make([]models.Permission, 0, len(options))
	for _, option := range options {
		grantable = append(grantable, option.Permission)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Permissions, rule.Required, rule.Each(rule.In(grantable...))),
		rule.Field(&f.Expiry, rule.Required, rule.In("day", "week", "month", "never")),
	), nil
}

// Index lists the user's own tokens, revoked and expired ones included.
func Index(r *web.Request) *web.Response {
	tokens, err := model.Query[models.AccessToken]().WhereEq("user_id", models.CurrentUser(r).ID).Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := models.GrantablePermissions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("AccessTokens/Index", inertia.Props{
		"tokens":      tokens,
		"permissions": permissions,
		"mcpUrl":      config.From(r).App.URL + "/api/mcp",
	})
}

// Store creates a token and flashes it, the only time it is ever shown.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}

	plain := "doc_" + rand.Text()
	slices.Sort(form.Permissions)
	token := models.AccessToken{
		UserID:      models.CurrentUser(r).ID,
		Name:        form.Name,
		TokenHash:   hash(plain),
		Permissions: db.JSON[[]models.Permission]{V: slices.Compact(form.Permissions)},
		ExpiresAt:   expiresAt(date.Now(r), form.Expiry),
	}
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", plain)

	return web.RedirectRoute("access-tokens.index")
}

func expiresAt(now time.Time, expiry string) *time.Time {
	switch expiry {
	case "day":
		return new(now.AddDate(0, 0, 1))
	case "week":
		return new(now.AddDate(0, 0, 7))
	case "month":
		return new(now.AddDate(0, 1, 0))
	}

	return nil
}

// Destroy revokes the token rather than deleting it, keeping a record of
// what was handed out.
func Destroy(r *web.Request) *web.Response {
	token, err := model.FromRoute[models.AccessToken](r, "token")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.RevokeAccessToken(&token)); err != nil {
		return web.Fail(err)
	}

	if token.RevokedAt == nil {
		if err := model.Update(r, &token, db.Values{"revoked_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("access-tokens.index")
}

// User is the request guard for agents: it finds the owner of a usable bearer
// token, so everything after it runs as that person.
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.AccessToken]().WhereEq("token_hash", hash(plain)).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	now := date.Now(r)
	if !token.IsUsable(now) {
		return nil, nil
	}

	user, err := models.Users{}.Find(r, strconv.FormatInt(token.UserID, 10))
	if user == nil || err != nil {
		return nil, err
	}

	if _, err := model.Query[models.AccessToken]().WhereEq("id", token.ID).Update(r, db.Values{"last_used_at": now}); err != nil {
		return nil, err
	}
	user.Token = &token

	return user, nil
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
