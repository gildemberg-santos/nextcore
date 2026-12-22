// Package repository implements service.Store on MongoDB.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/gildemberg-santos/nextcore/api/internal/domain"
	"github.com/gildemberg-santos/nextcore/api/internal/service"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Mongo struct {
	client   *mongo.Client
	database *mongo.Database
}

var _ service.Store = (*Mongo)(nil)

func Connect(ctx context.Context, uri, database string) (*Mongo, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		// The driver error may echo the URI, which holds the password.
		return nil, errors.New("invalid mongo configuration")
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("ping mongo: %w", err)
	}
	return &Mongo{client: client, database: client.Database(database)}, nil
}

func (m *Mongo) Close(ctx context.Context) error { return m.client.Disconnect(ctx) }

func (m *Mongo) Ping(ctx context.Context) error { return m.client.Ping(ctx, nil) }

// EnsureIndexes is idempotent.
func (m *Mongo) EnsureIndexes(ctx context.Context) error {
	unique := func(name string) *options.IndexOptionsBuilder { return options.Index().SetName(name).SetUnique(true) }
	indexes := map[string][]mongo.IndexModel{
		service.AdminUsers: {{Keys: bson.D{{Key: "email", Value: 1}}, Options: unique("email_unique")}},
		service.Sessions: {{
			Keys:    bson.D{{Key: "expiresAt", Value: 1}},
			Options: options.Index().SetName("expires_ttl").SetExpireAfterSeconds(0),
		}},
		service.Charges: {{
			Keys:    bson.D{{Key: "sourceId", Value: 1}, {Key: "reference", Value: 1}},
			Options: unique("source_reference_unique"),
		}},
		service.Orders:        {{Keys: bson.D{{Key: "customerId", Value: 1}}}},
		service.Subscriptions: {{Keys: bson.D{{Key: "customerId", Value: 1}}}},
	}
	for collection, models := range indexes {
		if _, err := m.database.Collection(collection).Indexes().CreateMany(ctx, models); err != nil {
			return fmt.Errorf("ensure indexes on %s: %w", collection, err)
		}
	}
	return nil
}

func query(filter service.Filter) bson.M {
	result := bson.M{}
	for key, value := range filter {
		result[key] = value
	}
	return result
}

func (m *Mongo) Find(ctx context.Context, collection string, filter service.Filter, out any) error {
	cursor, err := m.database.Collection(collection).Find(ctx, query(filter))
	if err != nil {
		return fmt.Errorf("find %s: %w", collection, err)
	}
	return cursor.All(ctx, out)
}

func (m *Mongo) Get(ctx context.Context, collection, id string, out any) error {
	err := m.database.Collection(collection).FindOne(ctx, bson.M{"_id": id}).Decode(out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.ErrNotFound
	}
	return err
}

func (m *Mongo) Insert(ctx context.Context, collection string, doc any) error {
	_, err := m.database.Collection(collection).InsertOne(ctx, doc)
	if mongo.IsDuplicateKeyError(err) {
		return domain.ErrConflict
	}
	return err
}

func (m *Mongo) Replace(ctx context.Context, collection, id string, doc any) error {
	result, err := m.database.Collection(collection).ReplaceOne(ctx, bson.M{"_id": id}, doc)
	if err == nil && result.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return err
}

func (m *Mongo) Delete(ctx context.Context, collection string, filter service.Filter) error {
	_, err := m.database.Collection(collection).DeleteMany(ctx, query(filter))
	return err
}

func (m *Mongo) NewID() string { return bson.NewObjectID().Hex() }
