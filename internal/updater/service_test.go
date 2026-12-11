package updater

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestRunAnnouncesEachNewVersionOnce(t *testing.T) {
	var mu sync.Mutex
	var announced []string
	svc := NewService(Checker{Current: "0.2.0", FeedURL: feed(t, 200, release)}, func(r Result) {
		mu.Lock()
		announced = append(announced, r.Latest)
		mu.Unlock()
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { svc.Run(ctx, time.Millisecond, 5*time.Millisecond); close(done) }()
	time.Sleep(60 * time.Millisecond) // several checks
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run must return when the context is cancelled")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(announced) != 1 || announced[0] != "0.3.0" {
		t.Fatalf("announced = %v, want [0.3.0] exactly once", announced)
	}
}

func TestCheckForUpdatesIsAvailableToTheUI(t *testing.T) {
	svc := NewService(Checker{Current: "0.2.0", FeedURL: feed(t, 200, release)}, func(Result) {})

	got, err := svc.CheckForUpdates(context.Background())
	if err != nil || !got.Available {
		t.Fatalf("CheckForUpdates() = %+v, %v", got, err)
	}
}
