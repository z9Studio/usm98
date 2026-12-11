// Command sync-version keeps the app version in ONE place, CHANGELOG.md
// (same approach as kora-os), and copies it everywhere else:
//
//	go run ./scripts/sync-version            # sync from the top CHANGELOG entry
//	go run ./scripts/sync-version minor      # bump (patch|minor|major|X.Y.Z), add an entry, sync
//
// Targets: build/config.yml (info.version → Info.plist, Windows metadata and the
// -X main.version ldflag) and frontend/package.json. It also regenerates the
// app identity (name, bundle ID) for Go and TS from build/config.yml `info:`,
// so branding lives in one place too. Run from the repo root;
// `make bump-version` / `make sync` also regenerate platform assets.
package main

import (
	"fmt"
	"os"
	"time"
)

const (
	changelogPath = "CHANGELOG.md"
	configPath    = "build/config.yml"
	packagePath   = "frontend/package.json"
	brandGoPath   = "internal/brand/brand_gen.go"
	brandTSPath   = "frontend/app/lib/brand.ts"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sync-version:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	changelog, err := os.ReadFile(changelogPath)
	if err != nil {
		return err
	}
	version, _, err := latestRelease(string(changelog))
	if err != nil {
		return err
	}

	if len(args) > 0 {
		next, err := bump(version, args[0])
		if err != nil {
			return err
		}
		updated := prependEntry(string(changelog), next, time.Now().Format("2006-01-02"))
		if err := os.WriteFile(changelogPath, []byte(updated), 0o644); err != nil { //nolint:gosec // tracked repo file, must stay readable
			return err
		}
		fmt.Printf("CHANGELOG.md: added [%s] — fill in the release notes\n", next)
		version = next
	}

	if err := rewrite(configPath, func(s string) (string, error) { return setConfigVersion(s, version) }); err != nil {
		return err
	}
	if err := rewrite(packagePath, func(s string) (string, error) { return setJSONVersion(s, version) }); err != nil {
		return err
	}
	fmt.Printf("version %s → %s, %s\n", version, configPath, packagePath)

	cfg, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	b, err := readBrand(string(cfg))
	if err != nil {
		return err
	}
	for path, content := range map[string]string{brandGoPath: b.goFile(), brandTSPath: b.tsFile()} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil { //nolint:gosec // tracked repo file, must stay readable
			return err
		}
	}
	fmt.Printf("brand %q (%s) → %s, %s\n", b.Name, b.ID, brandGoPath, brandTSPath)
	return nil
}

func rewrite(path string, edit func(string) (string, error)) error {
	data, err := os.ReadFile(path) //nolint:gosec // path is one of this command's constants
	if err != nil {
		return err
	}
	out, err := edit(string(data))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.WriteFile(path, []byte(out), 0o644) //nolint:gosec // tracked repo file, must stay readable
}
