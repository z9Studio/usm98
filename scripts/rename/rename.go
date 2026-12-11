// Command rename turns this boilerplate into a new project in one step: Go
// module path, app name, bundle ID, binary/package name, repo URL and the
// generated bindings folder all change together.
//
//	go run ./scripts/rename alo-system                    # dry run first: add -dry-run
//	go run ./scripts/rename -name "Alo" -id io.acme.alo -module github.com/acme/alo alo-system
//
// The current identity is read from go.mod and build/config.yml, never
// hard-coded, so the command also renames an already-renamed project.
// Defaults derived from the slug "alo-system": module <same owner>/alo-system,
// name "Alo System", bundle ID <same prefix>.alosystem.
//
// Dependencies, build output, .git and binary files are left alone. Run it
// from the repo root on a clean tree so `git diff` shows exactly what moved.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// identity is every name the project is known by.
type identity struct {
	Module string // Go module path, e.g. github.com/acme/alo-system
	Slug   string // binary, package and repo name, e.g. alo-system
	Name   string // display name, e.g. Alo System
	ID     string // reverse-DNS bundle identifier, e.g. com.acme.alosystem
}

// overrides replace the values target would otherwise derive from the slug.
type overrides struct{ Module, Name, ID string }

var (
	slugRe     = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	idRe       = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*(\.[A-Za-z][A-Za-z0-9-]*)+$`)
	moduleRe   = regexp.MustCompile(`^[A-Za-z0-9._~-]+(/[A-Za-z0-9._~-]+)*$`)
	goModRe    = regexp.MustCompile(`(?m)^module[ \t]+(\S+)`)
	cfgNameRe  = regexp.MustCompile(`(?m)^[ \t]+productName:[ \t]*"([^"]*)"`)
	cfgIDRe    = regexp.MustCompile(`(?m)^[ \t]+productIdentifier:[ \t]*"([^"]*)"`)
	skipDirs   = map[string]bool{".git": true, "node_modules": true, "dist": true, "bin": true, ".task": true, ".react-router": true, "coverage": true}
	errNoMatch = errors.New("not found")
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "rename:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fset := flag.NewFlagSet("rename", flag.ContinueOnError)
	var o overrides
	fset.StringVar(&o.Name, "name", "", `display name (default: title-cased slug, "Alo System")`)
	fset.StringVar(&o.ID, "id", "", "bundle identifier (default: current prefix + slug without dashes)")
	fset.StringVar(&o.Module, "module", "", "Go module path (default: current owner + slug)")
	dryRun := fset.Bool("dry-run", false, "list what would change, write nothing")
	fset.Usage = func() {
		_, _ = fmt.Fprintln(fset.Output(), "usage: go run ./scripts/rename [flags] <new-slug>") //nolint:errcheck // usage text to stderr
		fset.PrintDefaults()
	}
	if err := fset.Parse(args); err != nil {
		return err
	}
	if fset.NArg() != 1 {
		fset.Usage()
		return errors.New("expected exactly one argument: the new slug, e.g. alo-system")
	}

	cur, err := readCurrent(".")
	if err != nil {
		return err
	}
	next, err := target(cur, fset.Arg(0), o)
	if err != nil {
		return err
	}
	if cur == next {
		fmt.Println("already named that; nothing to do")
		return nil
	}

	fmt.Printf("module  %s → %s\nslug    %s → %s\nname    %s → %s\nid      %s → %s\n\n",
		cur.Module, next.Module, cur.Slug, next.Slug, cur.Name, next.Name, cur.ID, next.ID)
	changed, err := apply(".", cur, next, *dryRun)
	for _, f := range changed {
		fmt.Println("  ", f)
	}
	if err != nil {
		return err
	}
	if *dryRun {
		fmt.Printf("\n%d files would change (dry run, nothing written)\n", len(changed))
		return nil
	}
	fmt.Printf("\n%d files changed. Next: make check, then review `git diff`.\n", len(changed))
	fmt.Println("For a fresh history: rm -rf .git && git init")
	return nil
}

// readCurrent reads the project's identity from go.mod and build/config.yml.
func readCurrent(root string) (identity, error) {
	mod, err := find(filepath.Join(root, "go.mod"), goModRe)
	if err != nil {
		return identity{}, fmt.Errorf("go.mod module line: %w (run from the repo root)", err)
	}
	cfg := filepath.Join(root, "build", "config.yml")
	name, err := find(cfg, cfgNameRe)
	if err != nil {
		return identity{}, fmt.Errorf("build/config.yml productName: %w", err)
	}
	id, err := find(cfg, cfgIDRe)
	if err != nil {
		return identity{}, fmt.Errorf("build/config.yml productIdentifier: %w", err)
	}
	return identity{Module: mod, Slug: path.Base(mod), Name: name, ID: id}, nil
}

func find(file string, re *regexp.Regexp) (string, error) {
	b, err := os.ReadFile(file) //nolint:gosec // repo file chosen by us
	if err != nil {
		return "", err
	}
	m := re.FindSubmatch(b)
	if m == nil {
		return "", errNoMatch
	}
	return string(m[1]), nil
}

// target derives the new identity from slug, keeping the current module owner
// and bundle-ID prefix unless overridden.
func target(cur identity, slug string, o overrides) (identity, error) {
	if !slugRe.MatchString(slug) {
		return identity{}, fmt.Errorf("slug %q: use lowercase letters, digits and single dashes, e.g. alo-system", slug)
	}
	next := identity{Slug: slug, Module: o.Module, Name: o.Name, ID: o.ID}
	if next.Module == "" {
		next.Module = slug
		if dir := path.Dir(cur.Module); dir != "." {
			next.Module = dir + "/" + slug
		}
	}
	if next.Name == "" {
		words := strings.Split(slug, "-")
		for i, w := range words {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
		next.Name = strings.Join(words, " ")
	}
	if next.ID == "" {
		last := strings.ReplaceAll(slug, "-", "")
		next.ID = last
		if i := strings.LastIndex(cur.ID, "."); i >= 0 {
			next.ID = cur.ID[:i+1] + last
		}
	}
	if !moduleRe.MatchString(next.Module) {
		return identity{}, fmt.Errorf("module path %q is not valid", next.Module)
	}
	if !idRe.MatchString(next.ID) {
		return identity{}, fmt.Errorf("bundle id %q must be reverse-DNS, e.g. com.acme.alo", next.ID)
	}
	if strings.ContainsAny(next.Name, "\"\\<>&") {
		return identity{}, fmt.Errorf("name %q has characters that break plist/XML/Go strings", next.Name)
	}
	return next, nil
}

// replacer swaps old names for new ones, longest first so the module path
// wins over the bare slug inside it.
func replacer(cur, next identity) *strings.Replacer {
	var pairs []string
	add := func(o, n string) {
		if o != "" && o != n {
			pairs = append(pairs, o, n)
		}
	}
	add(cur.Module, next.Module)
	add(ownerRepo(cur.Module), ownerRepo(next.Module)) // api.github.com/repos/<owner>/<repo>
	add(cur.ID, next.ID)
	add(cur.Name, next.Name)
	add(cur.Slug, next.Slug)
	return strings.NewReplacer(pairs...)
}

func ownerRepo(module string) string {
	parts := strings.Split(module, "/")
	if len(parts) < 2 {
		return ""
	}
	return strings.Join(parts[len(parts)-2:], "/")
}

// apply rewrites every text file under root and moves files whose path holds
// an old name (the generated frontend/bindings/<module> tree). It returns the
// old paths of everything that changed; with dryRun nothing is written.
func apply(root string, cur, next identity, dryRun bool) ([]string, error) {
	rep := replacer(cur, next)

	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var changed []string
	for _, p := range files {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return changed, err
		}
		rel = filepath.ToSlash(rel)
		contentChanged, err := rewrite(p, rep, dryRun)
		if err != nil {
			return changed, fmt.Errorf("%s: %w", rel, err)
		}
		newRel := rep.Replace(rel)
		if newRel != rel && !dryRun {
			if err := move(root, rel, newRel); err != nil {
				return changed, err
			}
		}
		if contentChanged || newRel != rel {
			changed = append(changed, rel)
		}
	}
	return changed, nil
}

// rewrite replaces names in one text file, keeping its mode. Binary files
// (any NUL byte) are skipped.
func rewrite(p string, rep *strings.Replacer, dryRun bool) (bool, error) {
	b, err := os.ReadFile(p) //nolint:gosec // walking our own repo
	if err != nil {
		return false, err
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return false, nil
	}
	out := rep.Replace(string(b))
	if out == string(b) {
		return false, nil
	}
	if dryRun {
		return true, nil
	}
	fi, err := os.Stat(p)
	if err != nil {
		return false, err
	}
	return true, os.WriteFile(p, []byte(out), fi.Mode().Perm()) //nolint:gosec // G703: p comes from walking our own repo root
}

// move renames root/oldRel to root/newRel and removes directories it emptied.
func move(root, oldRel, newRel string) error {
	src, dst := filepath.Join(root, filepath.FromSlash(oldRel)), filepath.Join(root, filepath.FromSlash(newRel))
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("move %s: %s already exists", oldRel, newRel)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil { //nolint:gosec // repo dirs stay world-readable
		return err
	}
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	for dir := filepath.Dir(src); dir != filepath.Clean(root) && dir != "."; dir = filepath.Dir(dir) {
		if os.Remove(dir) != nil { // not empty (or gone): stop climbing
			break
		}
	}
	return nil
}
