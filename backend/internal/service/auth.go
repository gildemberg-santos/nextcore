package service

import (
	"context"
	"errors"
	"time"

	"github.com/gildemberg-santos/nextcore/api/internal/domain"
	"github.com/gildemberg-santos/nextcore/api/internal/platform/password"
	"github.com/gildemberg-santos/nextcore/api/internal/platform/token"
)

const (
	sessionIdle     = 8 * time.Hour
	sessionAbsolute = 7 * 24 * time.Hour
)

// Auth implements the opaque-token session used by the admin.
type Auth struct {
	store Store
	now   func() time.Time
}

func NewAuth(store Store) *Auth { return &Auth{store: store, now: time.Now} }

// Login returns the raw token that must live only in the HttpOnly cookie.
func (a *Auth) Login(ctx context.Context, email, plain string) (domain.AdminUser, string, error) {
	users, err := list[domain.AdminUser](ctx, a.store, AdminUsers, Filter{"email": domain.NormalizeEmail(email)})
	if err != nil {
		return domain.AdminUser{}, "", err
	}
	if len(users) != 1 {
		// Same cost as a real check, so timing does not reveal accounts.
		_, _ = password.Hash(plain)
		return domain.AdminUser{}, "", domain.ErrUnauthorized
	}
	if !password.Verify(users[0].PasswordHash, plain) {
		return domain.AdminUser{}, "", domain.ErrUnauthorized
	}
	raw, err := token.New()
	if err != nil {
		return domain.AdminUser{}, "", err
	}
	if err := a.store.Delete(ctx, Sessions, Filter{"userId": users[0].ID}); err != nil {
		return domain.AdminUser{}, "", err
	}
	now := a.now().UTC()
	session := domain.Session{
		TokenHash: token.Hash(raw), UserID: users[0].ID,
		ExpiresAt: now.Add(sessionIdle), AbsoluteExpiresAt: now.Add(sessionAbsolute),
	}
	return users[0], raw, a.store.Insert(ctx, Sessions, session)
}

func (a *Auth) Authenticate(ctx context.Context, raw string) (domain.AdminUser, error) {
	session, err := get[domain.Session](ctx, a.store, Sessions, token.Hash(raw))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.AdminUser{}, domain.ErrUnauthorized
	}
	if err != nil {
		return domain.AdminUser{}, err
	}
	now := a.now().UTC()
	if !now.Before(session.ExpiresAt) || !now.Before(session.AbsoluteExpiresAt) {
		return domain.AdminUser{}, domain.ErrUnauthorized
	}
	user, err := get[domain.AdminUser](ctx, a.store, AdminUsers, session.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.AdminUser{}, domain.ErrUnauthorized
	}
	if err != nil {
		return domain.AdminUser{}, err
	}
	session.ExpiresAt = now.Add(sessionIdle)
	if session.ExpiresAt.After(session.AbsoluteExpiresAt) {
		session.ExpiresAt = session.AbsoluteExpiresAt
	}
	return user, a.store.Replace(ctx, Sessions, session.TokenHash, session)
}

func (a *Auth) Logout(ctx context.Context, raw string) error {
	return a.store.Delete(ctx, Sessions, Filter{"_id": token.Hash(raw)})
}

// BootstrapOwner creates the first user only when none exists.
func (a *Auth) BootstrapOwner(ctx context.Context, name, email, plain string) (bool, error) {
	users, err := list[domain.AdminUser](ctx, a.store, AdminUsers, nil)
	if err != nil || len(users) > 0 {
		return false, err
	}
	if err := domain.ValidatePassword(plain); err != nil {
		return false, err
	}
	hash, err := password.Hash(plain)
	if err != nil {
		return false, err
	}
	user := domain.AdminUser{
		ID: a.store.NewID(), Name: name, Email: domain.NormalizeEmail(email), PasswordHash: hash,
	}
	return true, a.store.Insert(ctx, AdminUsers, user)
}
