// Package mongodb opens typed MongoDB connections.
//
// One *mongo.Client is created per URI (cluster) and shared by every
// database that uses that URI, so pools are not duplicated. Each connection
// is declared as a field of the service config (see cmd/api/config.go).
package mongodb

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.opentelemetry.io/otel"
)

// Conn configures one named database connection.
// Use it with an envPrefix, e.g. `envPrefix:"MONGO_PRIMARY_"`.
type Conn struct {
	URI      string        `env:"URI,required"`
	Database string        `env:"DATABASE,required"`
	MaxPool  uint64        `env:"MAX_POOL"          envDefault:"100"`
	MinPool  uint64        `env:"MIN_POOL"          envDefault:"0"`
	MaxIdle  time.Duration `env:"MAX_IDLE"          envDefault:"5m"`
	Timeout  time.Duration `env:"TIMEOUT"           envDefault:"10s"`
	ReadPref string        `env:"READ_PREFERENCE"   envDefault:"primary"`
}

type entry struct {
	client *mongo.Client
	first  Conn
	dbs    []string
}

// Clients owns the MongoDB clients of the process.
type Clients struct {
	logger  *slog.Logger
	mu      sync.Mutex
	clients map[string]*entry
}

// NewClients creates an empty set of clients.
func NewClients(logger *slog.Logger) *Clients {
	return &Clients{logger: logger, clients: map[string]*entry{}}
}

// Database returns the database for conn, connecting (and pinging) the
// cluster on first use. Later conns with the same URI reuse the client; their
// pool settings are ignored and a warning is logged.
func (c *Clients) Database(ctx context.Context, conn Conn) (*mongo.Database, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	rp, err := ParseReadPref(conn.ReadPref)
	if err != nil {
		return nil, err
	}
	// Read preference is set per database, so connections sharing a client
	// can still read from different members.
	dbOpts := options.Database().SetReadPreference(rp)

	key := clientKey(conn)
	if e, ok := c.clients[key]; ok {
		if poolSettingsDiffer(e.first, conn) {
			c.logger.WarnContext(ctx, "mongo pool settings ignored for shared client",
				"database", conn.Database, "shared_with", e.first.Database)
		}
		e.dbs = append(e.dbs, conn.Database)
		return e.client.Database(conn.Database, dbOpts), nil
	}

	opts := options.Client().
		ApplyURI(conn.URI).
		SetMaxPoolSize(conn.MaxPool).
		SetMinPoolSize(conn.MinPool).
		SetMaxConnIdleTime(conn.MaxIdle).
		SetTimeout(conn.Timeout).
		SetReadPreference(rp).
		SetCompressors([]string{"zstd", "snappy"}).
		SetMonitor(newMonitor(otel.GetTracerProvider()))

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("mongodb: connect database %q: %w", conn.Database, redact(err, conn.URI))
	}
	pingCtx, cancel := context.WithTimeout(ctx, conn.Timeout)
	defer cancel()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.WithoutCancel(ctx))
		return nil, fmt.Errorf("mongodb: ping database %q: %w", conn.Database, redact(err, conn.URI))
	}

	c.clients[key] = &entry{client: client, first: conn, dbs: []string{conn.Database}}
	c.logger.InfoContext(ctx, "mongo connected", "database", conn.Database)
	return client.Database(conn.Database, dbOpts), nil
}

// Ping checks every client. Errors name the databases, never the URI.
func (c *Clients) Ping(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var errs []error
	for _, e := range c.clients {
		if err := e.client.Ping(ctx, readpref.Primary()); err != nil {
			errs = append(errs, fmt.Errorf("mongodb: ping %v: %w", e.dbs, redact(err, e.first.URI)))
		}
	}
	return errors.Join(errs...)
}

// Close disconnects every client.
func (c *Clients) Close(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var errs []error
	for key, e := range c.clients {
		if err := e.client.Disconnect(ctx); err != nil {
			errs = append(errs, fmt.Errorf("mongodb: disconnect %v: %w", e.dbs, redact(err, e.first.URI)))
		}
		delete(c.clients, key)
	}
	return errors.Join(errs...)
}

// ParseReadPref converts a read preference mode name.
func ParseReadPref(s string) (*readpref.ReadPref, error) {
	switch s {
	case "primary", "":
		return readpref.Primary(), nil
	case "primaryPreferred":
		return readpref.PrimaryPreferred(), nil
	case "secondary":
		return readpref.Secondary(), nil
	case "secondaryPreferred":
		return readpref.SecondaryPreferred(), nil
	case "nearest":
		return readpref.Nearest(), nil
	}
	return nil, fmt.Errorf("mongodb: invalid read preference %q", s)
}

func clientKey(c Conn) string { return c.URI }

func poolSettingsDiffer(a, b Conn) bool {
	return a.MaxPool != b.MaxPool || a.MinPool != b.MinPool || a.MaxIdle != b.MaxIdle ||
		a.Timeout != b.Timeout
}
