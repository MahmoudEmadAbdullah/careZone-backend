// Package database wires the Mongo driver. Returns a *mongo.Database parsed
// from the URI plus the *mongo.Client so callers can manage the lifecycle.
package database

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Connect dials Mongo, pings it, and returns the default database from the URI.
func Connect(ctx context.Context, uri string) (*mongo.Database, *mongo.Client, error) {
	if uri == "" {
		return nil, nil, fmt.Errorf("mongo: empty uri")
	}

	clientOpts := options.Client().
		ApplyURI(uri).
		SetServerSelectionTimeout(5 * time.Second)

	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, nil, fmt.Errorf("mongo connect: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx, nil); err != nil {
		return nil, nil, fmt.Errorf("mongo ping: %w", err)
	}

	dbName := databaseFromURI(uri)
	if dbName == "" {
		dbName = "ma3ak-backend"
	}
	slog.Info("mongo connected", "database", dbName)
	return client.Database(dbName), client, nil
}

func databaseFromURI(uri string) string {
	// strip scheme
	if i := strings.Index(uri, "://"); i >= 0 {
		uri = uri[i+3:]
	}
	slash := strings.Index(uri, "/")
	if slash < 0 || slash == len(uri)-1 {
		return ""
	}
	rest := uri[slash+1:]
	if q := strings.Index(rest, "?"); q >= 0 {
		return rest[:q]
	}
	return rest
}
