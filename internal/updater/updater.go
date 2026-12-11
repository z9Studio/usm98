// Package updater checks GitHub Releases for a newer version (kora-os
// feature). It only informs — downloading happens in the user's browser from
// a validated https://github.com link.
package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ErrBadRelease is returned when the feed's data can't be trusted or parsed.
var ErrBadRelease = errors.New("unexpected release data")

const maxBody = 1 << 20 // 1 MiB: a release JSON is a few KB

// Result describes the newest release relative to the running version.
type Result struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Notes     string `json:"notes"`
	URL       string `json:"url"` // release page, always https://github.com/…
}

// Checker queries a GitHub "latest release" endpoint.
type Checker struct {
	Current string       // running version (X.Y.Z, or "dev")
	FeedURL string       // e.g. https://api.github.com/repos/<owner>/<repo>/releases/latest
	Client  *http.Client // optional; defaults to a 15 s timeout client
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
}

// Check fetches the latest release. Development builds never report updates.
func (c Checker) Check(ctx context.Context) (Result, error) {
	res := Result{Current: c.Current}
	if parse(c.Current) == nil {
		return res, nil // "dev" or unversioned build
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.FeedURL, nil)
	if err != nil {
		return res, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "desktop-app-updater")

	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return res, fmt.Errorf("fetch releases: %w", err)
	}
	// Read-only body: a close error can't lose data, so it is deliberately ignored.
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return res, fmt.Errorf("fetch releases: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return res, fmt.Errorf("read releases: %w", err)
	}
	if len(body) > maxBody {
		return res, fmt.Errorf("%w: response larger than %d bytes", ErrBadRelease, maxBody)
	}
	var rel githubRelease
	if err := json.Unmarshal(body, &rel); err != nil {
		return res, fmt.Errorf("%w: %w", ErrBadRelease, err)
	}

	latest := strings.TrimPrefix(rel.TagName, "v")
	if parse(latest) == nil {
		return res, fmt.Errorf("%w: tag %q is not a version", ErrBadRelease, rel.TagName)
	}
	if !isGitHubPage(rel.HTMLURL) {
		return res, fmt.Errorf("%w: download link %q is not https://github.com", ErrBadRelease, rel.HTMLURL)
	}

	res.Latest, res.Notes, res.URL = latest, rel.Body, rel.HTMLURL
	res.Available = newer(latest, c.Current)
	return res, nil
}

func isGitHubPage(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host == "github.com"
}

var semver = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

// parse returns [major, minor, patch] or nil.
func parse(v string) []int {
	m := semver.FindStringSubmatch(v)
	if m == nil {
		return nil
	}
	out := make([]int, 3)
	for i := range out {
		out[i], _ = strconv.Atoi(m[i+1])
	}
	return out
}

// newer reports a > b, comparing numerically (0.10.0 > 0.9.0).
func newer(a, b string) bool {
	x, y := parse(a), parse(b)
	for i := range 3 {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
