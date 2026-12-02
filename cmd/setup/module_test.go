package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const oldMod = "github.com/rankmyapp/go-service-boilerplate"

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
}

func read(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	require.NoError(t, err)
	return string(b)
}

func TestRewriteModulePath(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go.mod", "module "+oldMod+"\n\ngo 1.27\n")
	write(
		t,
		root,
		"a/a.go",
		"package a\n\nimport (\n\t\"fmt\"\n\n\t\""+oldMod+"/b\"\n)\n\n// keep comment\nvar _ = fmt.Sprint(b.X)\n",
	)
	write(t, root, "b/b.go", "package b\n\n// X mentions "+oldMod+" in a comment.\nvar X = 1\n")
	write(t, root, "Dockerfile", "RUN go build -ldflags \"-X "+oldMod+"/internal/platform/telemetry.Version=1\"\n")

	require.NoError(t, rewriteModulePath(root, oldMod, "github.com/acme/x"))

	assert.Contains(t, read(t, root, "go.mod"), "module github.com/acme/x\n")
	a := read(t, root, "a/a.go")
	assert.Contains(t, a, `"github.com/acme/x/b"`)
	assert.Contains(t, a, "// keep comment")
	assert.Contains(t, read(t, root, "b/b.go"), "github.com/acme/x in a comment")
	assert.Contains(t, read(t, root, "Dockerfile"), "github.com/acme/x/internal/platform/telemetry.Version")
}

func TestSelectDrop(t *testing.T) {
	drop, err := selectDrop([]string{"auth-v1", "example-user"})
	require.NoError(t, err)
	assert.True(t, drop["auth-v2"])
	assert.True(t, drop["cache-redis"])
	assert.True(t, drop["example-export"])
	assert.False(t, drop["auth-v1"])
	assert.False(t, drop["setup"], "setup block is removed only after success")

	_, err = selectDrop([]string{"nope"})
	assert.Error(t, err)
}

func TestApplyMarkers_ValidatesEverythingBeforeWriting(t *testing.T) {
	root := t.TempDir()
	write(t, root, "ok.go", "package x\n// setup:begin auth-v1\nvar A = 1\n// setup:end auth-v1\n")
	write(t, root, "broken.yml", "a: 1\n# setup:begin auth-v1\n")

	err := applyMarkers(root, map[string]bool{"auth-v1": true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "broken.yml")
	assert.Contains(t, read(t, root, "ok.go"), "var A = 1", "no file may change when any file is invalid")
}

func TestApplyMarkers_SkipsIgnoredDirs(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".git/x.yml", "# setup:begin auth-v1\n")
	write(t, root, "keep.env.example", "A=1\n")
	assert.NoError(t, applyMarkers(root, map[string]bool{"auth-v1": true}))
}
