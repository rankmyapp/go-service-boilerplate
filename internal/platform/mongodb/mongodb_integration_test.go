//go:build integration

package mongodb

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcmongo "github.com/testcontainers/testcontainers-go/modules/mongodb"
)

var uri string

func TestMain(m *testing.M) {
	ctx := context.Background()
	c, err := tcmongo.Run(ctx, "mongo:8")
	if err != nil {
		panic(err)
	}
	uri, err = c.ConnectionString(ctx)
	if err != nil {
		panic(err)
	}
	code := m.Run()
	_ = c.Terminate(ctx)
	os.Exit(code)
}

func TestDatabase_SharesClientForSameURI(t *testing.T) {
	var logBuf bytes.Buffer
	c := NewClients(slog.New(slog.NewTextHandler(&logBuf, nil)))

	a, err := c.Database(
		t.Context(),
		Conn{URI: uri, Database: "a", MaxPool: 10, Timeout: 5 * time.Second, ReadPref: "primary"},
	)
	require.NoError(t, err)
	b, err := c.Database(
		t.Context(),
		Conn{URI: uri, Database: "b", MaxPool: 50, Timeout: 5 * time.Second, ReadPref: "primary"},
	)
	require.NoError(t, err)

	assert.Same(t, a.Client(), b.Client())
	assert.Equal(t, "b", b.Name())
	assert.Contains(t, logBuf.String(), "pool settings ignored")
	assert.NotContains(t, logBuf.String(), uri)

	require.NoError(t, c.Ping(t.Context()))
	require.NoError(t, c.Close(t.Context()))
}

func TestDatabase_UnreachableFailsWithoutURIInError(t *testing.T) {
	c := NewClients(slog.New(slog.DiscardHandler))
	secret := "mongodb://user:s3cret@127.0.0.1:1/?serverSelectionTimeoutMS=300"
	_, err := c.Database(t.Context(), Conn{URI: secret, Database: "x", Timeout: time.Second, ReadPref: "primary"})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "s3cret")
}
