// Package system exposes read-only information about the running application.
package system

import "runtime"

// Info describes the application build and host platform.
type Info struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	OS      string `json:"os"`
	Arch    string `json:"arch"`
}

// Service is bound to the frontend via Wails.
type Service struct {
	name    string
	version string
}

// NewService returns a Service for the given app name and version.
func NewService(name, version string) *Service {
	return &Service{name: name, version: version}
}

// Info returns application metadata and the host platform.
func (s *Service) Info() Info {
	return Info{Name: s.name, Version: s.version, OS: runtime.GOOS, Arch: runtime.GOARCH}
}
