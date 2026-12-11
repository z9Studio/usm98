package main

import (
	"strings"
	"testing"
)

const configYML = `version: '3'
info:
  companyName: "Luvia"
  productName: "Go Boilerplate" # The name of the application
  productIdentifier: "com.luvia.goboilerplate"
  version: "0.2.0"
`

func TestReadBrand(t *testing.T) {
	b, err := readBrand(configYML)
	if err != nil {
		t.Fatal(err)
	}
	if b.Name != "Go Boilerplate" || b.ID != "com.luvia.goboilerplate" {
		t.Fatalf("brand = %+v", b)
	}
	if _, err := readBrand("info:\n  version: \"1\"\n"); err == nil {
		t.Fatal("missing productName must be an error")
	}
}

func TestBrandGoAndTSFiles(t *testing.T) {
	b := brand{Name: `My "App"`, ID: "com.example.app"}

	goSrc := b.goFile()
	ts := b.tsFile()

	for _, want := range []string{"package brand", `Name = "My \"App\""`, `ID = "com.example.app"`, "DO NOT EDIT"} {
		if !strings.Contains(goSrc, want) {
			t.Errorf("Go file missing %q:\n%s", want, goSrc)
		}
	}
	for _, want := range []string{`export const APP_NAME = "My \"App\"";`, `export const APP_ID = "com.example.app";`} {
		if !strings.Contains(ts, want) {
			t.Errorf("TS file missing %q:\n%s", want, ts)
		}
	}
}
