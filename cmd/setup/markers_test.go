package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStripMarkers(t *testing.T) {
	src := "a\n// setup:begin x\nb\n// setup:end x\nc\n"

	got, err := stripMarkers([]byte(src), map[string]bool{"x": true}, "//")
	require.NoError(t, err)
	assert.Equal(t, "a\nc\n", string(got))

	got, err = stripMarkers([]byte(src), map[string]bool{}, "//")
	require.NoError(t, err)
	assert.Equal(t, "a\nb\nc\n", string(got))
}

func TestStripMarkers_IndentedMarkers(t *testing.T) {
	src := "func f() {\n\t// setup:begin x\n\tg()\n\t// setup:end x\n}\n"
	got, err := stripMarkers([]byte(src), map[string]bool{"x": true}, "//")
	require.NoError(t, err)
	assert.Equal(t, "func f() {\n}\n", string(got))
}

func TestStripMarkers_NoMarkersIsNoop(t *testing.T) {
	src := "a\nb\n"
	got, err := stripMarkers([]byte(src), map[string]bool{"x": true}, "//")
	require.NoError(t, err)
	assert.Equal(t, src, string(got))
}

func TestStripMarkers_Unbalanced(t *testing.T) {
	_, err := stripMarkers([]byte("a\n// setup:begin x\nb\n"), nil, "//")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "2:")

	_, err = stripMarkers([]byte("a\n// setup:end x\n"), nil, "//")
	assert.Error(t, err)

	_, err = stripMarkers([]byte("// setup:begin x\n// setup:begin y\n// setup:end y\n// setup:end x\n"), nil, "//")
	assert.Error(t, err, "nested markers are not allowed")

	_, err = stripMarkers([]byte("// setup:begin x\n// setup:end y\n"), nil, "//")
	assert.Error(t, err, "end must close the open module")
}

func TestStripMarkers_HashPrefix(t *testing.T) {
	src := "A=1\n# setup:begin cache-redis\nREDIS_ADDR=x\n# setup:end cache-redis\nB=2\n"
	got, err := stripMarkers([]byte(src), map[string]bool{"cache-redis": true}, "#")
	require.NoError(t, err)
	assert.Equal(t, "A=1\nB=2\n", string(got))
}

func TestStripMarkers_OtherPrefixIgnored(t *testing.T) {
	src := "# setup:begin x\nb\n# setup:end x\n"
	got, err := stripMarkers([]byte(src), map[string]bool{"x": true}, "//")
	require.NoError(t, err)
	assert.Equal(t, src, string(got))
}

// The "setup" block must survive the module pass untouched, so the final pass can remove it.
func TestStripMarkers_SetupBlockSurvivesModulePass(t *testing.T) {
	src := "a\n# setup:begin setup\nb\n# setup:end setup\n"
	got, err := stripMarkers([]byte(src), map[string]bool{"auth-v1": true}, "#")
	require.NoError(t, err)
	assert.Equal(t, src, string(got))

	got, err = stripMarkers(got, map[string]bool{setupModule: true}, "#")
	require.NoError(t, err)
	assert.Equal(t, "a\n", string(got))
}

func TestStripMarkers_MarkdownPrefix(t *testing.T) {
	src := "a\n<!-- setup:begin setup -->\nonly in the template\n<!-- setup:end setup -->\nb\n"
	got, err := stripMarkers([]byte(src), map[string]bool{setupModule: true}, "<!--")
	require.NoError(t, err)
	assert.Equal(t, "a\nb\n", string(got))
	assert.Equal(t, "<!--", markerPrefix("docs/x.md"))
}
