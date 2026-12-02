// Command setup turns the boilerplate into a new service. Run it once:
//
//	go run ./cmd/setup                       # interactive
//	go run ./cmd/setup -module github.com/rankmyapp/my-svc -service my-svc \
//	    -keep auth-v1,auth-v2,example-user -yes
//
// It renames the Go module, removes the modules you do not keep (code,
// config, env vars, compose services, CI steps), runs go mod tidy, build and
// tests, and on success deletes itself.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

const (
	templateModule  = "github.com/rankmyapp/go-service-boilerplate"
	templateService = "go-service-boilerplate"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "setup failed:", err)
		os.Exit(1)
	}
}

type options struct {
	module  string
	service string
	keep    []string
	yes     bool
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	module := fs.String("module", "", "new Go module path, e.g. github.com/rankmyapp/my-service")
	service := fs.String("service", "", "service name (ECR, Sonar, SERVICE_NAME); default: last part of -module")
	keep := fs.String("keep", "", "comma-separated modules to keep (empty = none); only with -yes")
	yes := fs.Bool("yes", false, "non-interactive: use the flags as given")
	if err := fs.Parse(args); err != nil {
		return err
	}

	opts := options{module: *module, service: *service, yes: *yes}
	if *yes {
		for k := range strings.SplitSeq(*keep, ",") {
			if k = strings.TrimSpace(k); k != "" {
				opts.keep = append(opts.keep, k)
			}
		}
	} else if err := ask(&opts, bufio.NewReader(stdin), stdout); err != nil {
		return err
	}
	if opts.module == "" {
		return errors.New("-module is required")
	}
	if opts.service == "" {
		opts.service = path.Base(opts.module)
	}

	root, err := os.Getwd()
	if err != nil {
		return err
	}
	return apply(root, opts, stdout)
}

func ask(opts *options, in *bufio.Reader, out io.Writer) error {
	line := func(prompt, def string) (string, error) {
		if def != "" {
			fmt.Fprintf(out, "%s [%s]: ", prompt, def)
		} else {
			fmt.Fprintf(out, "%s: ", prompt)
		}
		s, err := in.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		if s = strings.TrimSpace(s); s == "" {
			return def, nil
		}
		return s, nil
	}

	var err error
	if opts.module, err = line("Go module path (e.g. github.com/rankmyapp/my-service)", opts.module); err != nil {
		return err
	}
	if opts.service, err = line("Service name", path.Base(opts.module)); err != nil {
		return err
	}
	fmt.Fprintln(out, "Modules (Y = keep, n = remove):")
	for _, m := range modules {
		ans, err := line(fmt.Sprintf("  %-15s %s", m.Name, m.Desc), "Y")
		if err != nil {
			return err
		}
		if !strings.EqualFold(ans, "n") && !strings.EqualFold(ans, "no") {
			opts.keep = append(opts.keep, m.Name)
		}
	}
	return nil
}

func apply(root string, opts options, out io.Writer) error {
	drop, err := selectDrop(opts.keep)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "→ keeping: %v\n", opts.keep)

	if err := applyMarkers(root, drop); err != nil {
		return fmt.Errorf("markers: %w", err)
	}
	if err := removeModuleDirs(root, drop); err != nil {
		return err
	}
	if err := rewriteModulePath(root, templateModule, opts.module); err != nil {
		return err
	}
	if err := replaceInFiles(root, templateService, opts.service); err != nil {
		return err
	}

	for _, args := range [][]string{
		{"mod", "tidy"},
		{"fmt", "./..."}, // removing marker lines changes struct field alignment
		{"build", "./..."},
		{"vet", "./..."},
		{"vet", "-tags=integration", "./..."}, // compiles integration tests without running them
		{"test", "./..."},
	} {
		fmt.Fprintf(out, "→ go %s\n", strings.Join(args, " "))
		cmd := exec.CommandContext(context.Background(), "go", args...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = root, out, out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("go %s: %w (cmd/setup was kept; fix and run it again)", strings.Join(args, " "), err)
		}
	}

	if err := applyMarkers(root, map[string]bool{setupModule: true}); err != nil {
		return err
	}
	// The boilerplate's own design docs and the setup command are not part of the new service.
	for _, dir := range []string{filepath.Join("cmd", "setup"), filepath.Join("docs", "superpowers")} {
		if err := os.RemoveAll(filepath.Join(root, dir)); err != nil {
			return err
		}
	}
	fmt.Fprintln(out, "✓ done. Next: make lint-install hooks dev")
	return nil
}
