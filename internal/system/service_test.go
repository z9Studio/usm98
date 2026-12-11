package system_test

import (
	"runtime"
	"testing"

	"github.com/luviaGroup/go-boilerplate/internal/system"
)

func TestInfoReportsAppMetadataAndPlatform(t *testing.T) {
	svc := system.NewService("Go Boilerplate", "1.2.3")

	got := svc.Info()

	want := system.Info{
		Name:    "Go Boilerplate",
		Version: "1.2.3",
		OS:      runtime.GOOS,
		Arch:    runtime.GOARCH,
	}
	if got != want {
		t.Fatalf("Info() = %+v, want %+v", got, want)
	}
}
