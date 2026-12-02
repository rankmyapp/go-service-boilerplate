//go:build integration

package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// checkUsersRoute exercises the example-user module through the real server.
func checkUsersRoute(t *testing.T, base string) {
	t.Helper()
	resp, err := http.Post(base+"/api/v1/users", "application/json",
		strings.NewReader(`{"name":"Ana","email":"ana@example.com"}`))
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}
