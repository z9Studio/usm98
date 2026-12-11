package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var oldApp = identity{
	Module: "github.com/acme/old-app",
	Slug:   "old-app",
	Name:   "Old App",
	ID:     "com.acme.oldapp",
}

func TestTargetDerivesEverythingFromTheSlug(t *testing.T) {
	got, err := target(oldApp, "alo-system", overrides{})
	if err != nil {
		t.Fatal(err)
	}
	want := identity{
		Module: "github.com/acme/alo-system",
		Slug:   "alo-system",
		Name:   "Alo System",
		ID:     "com.acme.alosystem",
	}
	if got != want {
		t.Fatalf("target = %+v, want %+v", got, want)
	}
}

func TestTargetOverrides(t *testing.T) {
	got, err := target(oldApp, "alo-system", overrides{
		Module: "github.com/newco/alo", Name: "Alo", ID: "io.newco.alo",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := identity{Module: "github.com/newco/alo", Slug: "alo-system", Name: "Alo", ID: "io.newco.alo"}
	if got != want {
		t.Fatalf("target = %+v, want %+v", got, want)
	}
}

func TestTargetRejectsBadInput(t *testing.T) {
	for _, slug := range []string{"", "Alo", "alo system", "-alo", "alo_system", "1alo"} {
		if _, err := target(oldApp, slug, overrides{}); err == nil {
			t.Errorf("slug %q accepted", slug)
		}
	}
	if _, err := target(oldApp, "alo", overrides{ID: "alo"}); err == nil {
		t.Error("non reverse-DNS id accepted")
	}
	if _, err := target(oldApp, "alo", overrides{Module: "alo system"}); err == nil {
		t.Error("bad module path accepted")
	}
}

func TestReadCurrent(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go.mod", "module github.com/acme/old-app\n\ngo 1.27\n")
	write(t, root, "build/config.yml", "version: '3'\ninfo:\n  companyName: \"Acme\"\n  productName: \"Old App\"\n  productIdentifier: \"com.acme.oldapp\"\n")

	got, err := readCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != oldApp {
		t.Fatalf("readCurrent = %+v, want %+v", got, oldApp)
	}
}

func TestApplyRewritesContentsAndPaths(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go.mod", "module github.com/acme/old-app\n")
	write(t, root, "main.go", `import "github.com/acme/old-app/internal/brand"`)
	write(t, root, "internal/brand/feed.go", `"https://api.github.com/repos/acme/old-app/releases/latest"`)
	write(t, root, "build/config.yml", `productName: "Old App"`+"\n"+`productIdentifier: "com.acme.oldapp"`)
	write(t, root, "build/darwin/Info.dev.plist", "<string>com.acme.oldapp.dev</string><string>Old App.app</string>")
	write(t, root, "Taskfile.yml", `APP_NAME: "old-app"`)
	write(t, root, "frontend/bindings/github.com/acme/old-app/internal/system/index.ts", "export {}")
	write(t, root, "frontend/node_modules/old-app/index.js", "old-app")
	write(t, root, "frontend/dist/client/index.html", "Old App")
	write(t, root, "icon.png", "\x89PNG\x00old-app")
	if err := os.Chmod(filepath.Join(root, "Taskfile.yml"), 0o755); err != nil {
		t.Fatal(err)
	}

	next := identity{Module: "github.com/newco/alo-system", Slug: "alo-system", Name: "Alo System", ID: "com.newco.alosystem"}
	changed, err := apply(root, oldApp, next, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) == 0 {
		t.Fatal("nothing reported as changed")
	}

	for file, want := range map[string]string{
		"go.mod":                      "module github.com/newco/alo-system\n",
		"main.go":                     `import "github.com/newco/alo-system/internal/brand"`,
		"internal/brand/feed.go":      `"https://api.github.com/repos/newco/alo-system/releases/latest"`,
		"build/config.yml":            `productName: "Alo System"` + "\n" + `productIdentifier: "com.newco.alosystem"`,
		"build/darwin/Info.dev.plist": "<string>com.newco.alosystem.dev</string><string>Alo System.app</string>",
		"Taskfile.yml":                `APP_NAME: "alo-system"`,
		"frontend/bindings/github.com/newco/alo-system/internal/system/index.ts": "export {}",
		// Dependencies, build output and binaries are never touched.
		"frontend/node_modules/old-app/index.js": "old-app",
		"frontend/dist/client/index.html":        "Old App",
		"icon.png":                               "\x89PNG\x00old-app",
	} {
		if got := read(t, root, file); got != want {
			t.Errorf("%s = %q, want %q", file, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "frontend/bindings/github.com/acme")); !os.IsNotExist(err) {
		t.Errorf("old bindings dir left behind (err=%v)", err)
	}
	if fi, err := os.Stat(filepath.Join(root, "Taskfile.yml")); err != nil || fi.Mode().Perm() != 0o755 {
		t.Errorf("file mode not preserved: %v %v", fi.Mode(), err)
	}
}

func TestApplyDryRunWritesNothing(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go.mod", "module github.com/acme/old-app\n")
	write(t, root, "frontend/bindings/github.com/acme/old-app/a.ts", "x")

	next := identity{Module: "github.com/acme/alo", Slug: "alo", Name: "Alo", ID: "com.acme.alo"}
	changed, err := apply(root, oldApp, next, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 2 {
		t.Errorf("dry run reported %v, want go.mod and the bindings file", changed)
	}
	if got := read(t, root, "go.mod"); !strings.Contains(got, "old-app") {
		t.Errorf("dry run rewrote go.mod: %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "frontend/bindings/github.com/acme/old-app/a.ts")); err != nil {
		t.Errorf("dry run moved a file: %v", err)
	}
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil { //nolint:gosec // test fixture
		t.Fatal(err)
	}
}

func read(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel)) //nolint:gosec // test fixture
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
