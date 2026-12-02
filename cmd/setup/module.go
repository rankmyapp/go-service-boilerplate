package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type moduleSpec struct {
	Name string
	Desc string
	// Paths are files or directories removed with the module.
	Paths []string
}

var modules = []moduleSpec{
	{"auth-v1", "legacy auth-service JWT (HS256/RS256)", []string{
		"internal/platform/auth/authv1", "cmd/api/module_authv1.go",
	}},
	{"auth-v2", "Samurai identity from Kong gateway-access headers", []string{
		"internal/platform/auth/authv2", "cmd/api/module_authv2.go",
	}},
	{"cache-redis", "Redis client + typed cache with singleflight", []string{
		"internal/platform/cache", "cmd/api/module_redis.go", "cmd/api/module_redis_integration_test.go",
	}},
	{"example-user", "EXAMPLE: users CRUD with pagination and Mongo", []string{
		"internal/user", "cmd/api/module_user.go", "cmd/api/module_user_integration_test.go",
	}},
	{"example-export", "EXAMPLE: CSV/PDF/JPEG streaming export + SSE demo", []string{
		"internal/export", "cmd/api/module_export.go",
	}},
}

// setupModule marks blocks that exist only while setup has not run yet.
const setupModule = "setup"

// skipDirs are never touched by setup.
var skipDirs = map[string]bool{
	".git": true, "bin": true, "tmp": true, "vendor": true, "node_modules": true,
	".superpowers": true, filepath.Join("cmd", "setup"): true,
}

// selectDrop returns the modules not in keep.
func selectDrop(keep []string) (map[string]bool, error) {
	drop := map[string]bool{}
	for _, k := range keep {
		if !slices.ContainsFunc(modules, func(m moduleSpec) bool { return m.Name == k }) {
			return nil, fmt.Errorf("unknown module %q", k)
		}
	}
	for _, m := range modules {
		if !slices.Contains(keep, m.Name) {
			drop[m.Name] = true
		}
	}
	return drop, nil
}

// markerPrefix returns the comment prefix used for markers in path, or ""
// when the file type never carries markers.
func markerPrefix(path string) string {
	base := filepath.Base(path)
	switch {
	case strings.HasSuffix(base, ".go"):
		return "//"
	case strings.HasSuffix(base, ".md"):
		return "<!--"
	case base == "Makefile", base == "Dockerfile", strings.HasSuffix(base, ".env.example"),
		strings.HasSuffix(base, ".yml"), strings.HasSuffix(base, ".yaml"),
		strings.HasSuffix(base, ".toml"), strings.HasSuffix(base, ".properties"):
		return "#"
	}
	return ""
}

// walkFiles calls fn for every regular file under root outside skipDirs.
func walkFiles(root string, fn func(rel string) error) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			if skipDirs[rel] {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return fn(rel)
	})
}

// applyMarkers strips the blocks of dropped modules in every file. All files
// are processed in memory first; nothing is written if any file is invalid.
func applyMarkers(root string, drop map[string]bool) error {
	pending := map[string][]byte{}
	var errs []error
	err := walkFiles(root, func(rel string) error {
		prefix := markerPrefix(rel)
		if prefix == "" {
			return nil
		}
		src, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return err
		}
		out, err := stripMarkers(src, drop, prefix)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s:%w", rel, err))
			return nil
		}
		if !bytes.Equal(src, out) {
			pending[rel] = out
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	for rel, out := range pending {
		if err := os.WriteFile(filepath.Join(root, rel), out, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// removeModuleDirs deletes the files and directories of dropped modules.
func removeModuleDirs(root string, drop map[string]bool) error {
	for _, m := range modules {
		if !drop[m.Name] {
			continue
		}
		for _, d := range m.Paths {
			if err := os.RemoveAll(filepath.Join(root, d)); err != nil {
				return err
			}
		}
	}
	return nil
}

// rewriteModulePath replaces the module path in go.mod, imports, comments
// and build files. The full path is a unique string, so a plain replace is
// exact; Go files are re-parsed by the build that setup runs afterwards.
func rewriteModulePath(root, oldPath, newPath string) error {
	return replaceInFiles(root, oldPath, newPath)
}

func replaceInFiles(root, old, repl string) error {
	if old == repl {
		return nil
	}
	return walkFiles(root, func(rel string) error {
		p := filepath.Join(root, rel)
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if bytes.IndexByte(src, 0) >= 0 || !bytes.Contains(src, []byte(old)) {
			return nil // binary or untouched
		}
		info, err := os.Stat(p)
		if err != nil {
			return err
		}
		return os.WriteFile(p, bytes.ReplaceAll(src, []byte(old), []byte(repl)), info.Mode().Perm())
	})
}
