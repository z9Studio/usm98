package notify

import (
	"errors"
	"testing"
)

type sent struct{ title, body, link string }

type fakeSender struct {
	sent []sent
	fail error
}

func (f *fakeSender) Send(title, body, link string) error {
	if f.fail != nil {
		return f.fail
	}
	f.sent = append(f.sent, sent{title, body, link})
	return nil
}

func TestNotifySendsANativeNotification(t *testing.T) {
	fake := &fakeSender{}
	svc := NewService(fake, func(string) {})

	if err := svc.Notify("Update ready", "v0.3.0", "/settings"); err != nil {
		t.Fatal(err)
	}
	if len(fake.sent) != 1 || fake.sent[0] != (sent{"Update ready", "v0.3.0", "/settings"}) {
		t.Fatalf("sent = %+v", fake.sent)
	}
}

func TestNotifyRejectsLinksOutsideTheApp(t *testing.T) {
	svc := NewService(&fakeSender{}, func(string) {})

	if err := svc.Notify("x", "y", "https://evil.example"); !errors.Is(err, ErrInvalidLink) {
		t.Fatalf("err = %v, want ErrInvalidLink", err)
	}
}

func TestNotifyIsUnavailableWithoutASender(t *testing.T) {
	svc := NewService(nil, func(string) {}) // e.g. macOS dev build outside an .app bundle

	if err := svc.Notify("x", "y", ""); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

func TestClickingANotificationOpensItsLink(t *testing.T) {
	var opened []string
	svc := NewService(&fakeSender{}, func(path string) { opened = append(opened, path) })

	svc.Clicked(map[string]any{"link": "/settings"})
	svc.Clicked(map[string]any{"link": "https://evil.example"}) // tampered: ignored
	svc.Clicked(nil)                                            // no link: just show the app

	if len(opened) != 2 || opened[0] != "/settings" || opened[1] != "" {
		t.Fatalf("opened = %q, want [/settings, \"\"]", opened)
	}
}
