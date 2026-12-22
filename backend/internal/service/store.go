// Package service applies the admin use cases over a Store.
package service

import (
	"context"

	"github.com/gildemberg-santos/nextcore/api/internal/domain"
)

// Collection names, shared by every Store implementation.
const (
	Customers     = "customers"
	Orders        = "orders"
	Subscriptions = "subscriptions"
	Charges       = "charges"
	CashEntries   = "cash_entries"
	AdminUsers    = "admin_users"
	Sessions      = "sessions"
)

// Filter matches documents by field equality (bson field names).
type Filter map[string]any

// Store is the persistence surface. Get returns domain.ErrNotFound, Insert
// returns domain.ErrConflict on a duplicate key.
type Store interface {
	Find(ctx context.Context, collection string, filter Filter, out any) error
	Get(ctx context.Context, collection, id string, out any) error
	Insert(ctx context.Context, collection string, doc any) error
	Replace(ctx context.Context, collection, id string, doc any) error
	Delete(ctx context.Context, collection string, filter Filter) error
	NewID() string
}

func list[T any](ctx context.Context, store Store, collection string, filter Filter) ([]T, error) {
	items := []T{}
	if err := store.Find(ctx, collection, filter, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func get[T any](ctx context.Context, store Store, collection, id string) (T, error) {
	var item T
	err := store.Get(ctx, collection, id, &item)
	return item, err
}

func rule(message string) error { return &domain.RuleError{Message: message} }
