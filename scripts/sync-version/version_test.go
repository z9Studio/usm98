package main

import (
	"strings"
	"testing"
)

const changelog = `# Changelog

## [0.2.0] - 2026-11-20

- **Spotlight** and system tray

## [0.1.0] - 2026-11-19

- First release
`

func TestLatestReleaseReadsTheTopEntry(t *testing.T) {
	ver, date, err := latestRelease(changelog)
	if err != nil || ver != "0.2.0" || date != "2026-11-20" {
		t.Fatalf("latestRelease() = %q, %q, %v; want 0.2.0, 2026-11-20", ver, date, err)
	}
	if _, _, err := latestRelease("# Changelog\n"); err == nil {
		t.Fatal("want an error when there is no release header")
	}
}

func TestBump(t *testing.T) {
	tests := []struct{ cur, bump, want string }{
		{"0.2.0", "patch", "0.2.1"},
		{"0.2.3", "minor", "0.3.0"},
		{"0.2.3", "major", "1.0.0"},
		{"0.2.3", "1.4.0", "1.4.0"},
	}
	for _, tt := range tests {
		got, err := bump(tt.cur, tt.bump)
		if err != nil || got != tt.want {
			t.Errorf("bump(%q, %q) = %q, %v; want %q", tt.cur, tt.bump, got, err, tt.want)
		}
	}
	for _, bad := range []string{"huge", "1.2", "v1.2.3"} {
		if _, err := bump("0.2.0", bad); err == nil {
			t.Errorf("bump(%q) error = nil, want invalid", bad)
		}
	}
}

func TestPrependEntryGoesAboveTheLatestRelease(t *testing.T) {
	out := prependEntry(changelog, "0.3.0", "2026-12-01")

	if !strings.Contains(out, "## [0.3.0] - 2026-12-01\n\n- \n\n## [0.2.0]") {
		t.Fatalf("new entry not placed above 0.2.0:\n%s", out)
	}
	if ver, _, _ := latestRelease(out); ver != "0.3.0" {
		t.Fatalf("latest after prepend = %q, want 0.3.0", ver)
	}
}

func TestSetConfigVersionOnlyTouchesInfoVersion(t *testing.T) {
	cfg := `version: '3'
info:
  productName: "Go Boilerplate"
  version: "0.1.0" # The application version
# ios:
#   version: "0.0.1"
`
	out, err := setConfigVersion(cfg, "0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `  version: "0.2.0" # The application version`) {
		t.Fatalf("info.version not updated:\n%s", out)
	}
	if !strings.Contains(out, "version: '3'") || !strings.Contains(out, `#   version: "0.0.1"`) {
		t.Fatalf("other version keys must be untouched:\n%s", out)
	}
}

func TestSetJSONVersionRewritesTheTopLevelKey(t *testing.T) {
	out, err := setJSONVersion("{\n  \"name\": \"x\",\n  \"version\": \"0.1.0\",\n  \"private\": true\n}\n", "0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"version": "0.2.0"`) || !strings.Contains(out, `"private": true`) {
		t.Fatalf("got:\n%s", out)
	}
	added, err := setJSONVersion("{\n  \"name\": \"x\"\n}\n", "0.2.0")
	if err != nil || !strings.Contains(added, `"version": "0.2.0"`) {
		t.Fatalf("missing key should be added, got %q, %v", added, err)
	}
}
