package updater

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func feed(t *testing.T, status int, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("requests must carry a User-Agent (GitHub API requires one)")
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

const release = `{"tag_name":"v0.3.0","html_url":"https://github.com/luviaGroup/go-boilerplate/releases/tag/v0.3.0","body":"- Faster","published_at":"2026-12-01T00:00:00Z"}`

func TestCheckReportsANewerRelease(t *testing.T) {
	c := Checker{Current: "0.2.0", FeedURL: feed(t, 200, release)}

	got, err := c.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Available || got.Latest != "0.3.0" || got.Notes != "- Faster" || !strings.HasPrefix(got.URL, "https://github.com/") {
		t.Fatalf("result = %+v", got)
	}
}

func TestCheckUpToDate(t *testing.T) {
	for _, current := range []string{"0.3.0", "0.10.0", "1.0.0"} {
		c := Checker{Current: current, FeedURL: feed(t, 200, release)}
		got, err := c.Check(context.Background())
		if err != nil || got.Available {
			t.Errorf("current %s: available=%v err=%v, want up to date", current, got.Available, err)
		}
	}
}

func TestCheckComparesVersionsNumerically(t *testing.T) {
	c := Checker{Current: "0.9.0", FeedURL: feed(t, 200, strings.Replace(release, "v0.3.0", "v0.10.0", 1))}
	got, _ := c.Check(context.Background())
	if !got.Available {
		t.Fatal("0.10.0 > 0.9.0 must be an update (string compare would say no)")
	}
}

func TestCheckRejectsNonGitHubDownloadLinks(t *testing.T) {
	for _, bad := range []string{"http://github.com/x", "https://evil.example/x", "javascript:alert(1)"} {
		body := strings.Replace(release, "https://github.com/luviaGroup/go-boilerplate/releases/tag/v0.3.0", bad, 1)
		c := Checker{Current: "0.2.0", FeedURL: feed(t, 200, body)}
		if _, err := c.Check(context.Background()); !errors.Is(err, ErrBadRelease) {
			t.Errorf("url %q: err = %v, want ErrBadRelease", bad, err)
		}
	}
}

func TestCheckLimitsTheResponseSize(t *testing.T) {
	huge := `{"tag_name":"v9.9.9","body":"` + strings.Repeat("x", 2<<20) + `"}`
	c := Checker{Current: "0.2.0", FeedURL: feed(t, 200, huge)}

	if _, err := c.Check(context.Background()); err == nil {
		t.Fatal("a response over the size limit must fail, not be read whole")
	}
}

func TestCheckFailsOnHTTPErrorsAndHonoursContext(t *testing.T) {
	c := Checker{Current: "0.2.0", FeedURL: feed(t, 403, `{"message":"rate limited"}`)}
	if _, err := c.Check(context.Background()); err == nil {
		t.Error("HTTP 403 must be an error")
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer slow.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := (Checker{Current: "0.2.0", FeedURL: slow.URL}).Check(ctx); err == nil {
		t.Error("a cancelled context must abort the request")
	}
}

func TestDevBuildsNeverReportUpdates(t *testing.T) {
	c := Checker{Current: "dev", FeedURL: feed(t, 200, release)}

	got, err := c.Check(context.Background())
	if err != nil || got.Available {
		t.Fatalf("dev build: available=%v err=%v", got.Available, err)
	}
}
