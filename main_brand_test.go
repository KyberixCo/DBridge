package main

import (
	"testing"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

func TestParseHexColor(t *testing.T) {
	got, ok := parseHexColor("#F5F5F5")
	if !ok {
		t.Fatal("expected #F5F5F5 to parse")
	}
	if want := (options.RGBA{R: 245, G: 245, B: 245, A: 255}); got != want {
		t.Fatalf("parseHexColor(#F5F5F5) = %+v, want %+v", got, want)
	}
	if got, ok := parseHexColor("#05090c"); !ok || got != (options.RGBA{R: 5, G: 9, B: 12, A: 255}) {
		t.Fatalf("parseHexColor(#05090c) = %+v ok=%v, want opaque 5,9,12", got, ok)
	}
	for _, invalid := range []string{"", "nope", "#fff", "#12345", "#1234567", "#12345g"} {
		if _, ok := parseHexColor(invalid); ok {
			t.Fatalf("parseHexColor(%q) accepted an invalid value", invalid)
		}
	}
}

func TestWindowPresentationFollowsAppTheme(t *testing.T) {
	t.Cleanup(func() {
		appTheme = "dark"
		appBackground = "#050505"
		appTitle = "KYBERIX // DBRIDGE"
	})

	appTheme = "light"
	if windowTheme() != windows.Light {
		t.Fatalf("light theme: windowTheme() = %v, want Light", windowTheme())
	}
	if macAppearance() != mac.NSAppearanceNameAqua {
		t.Fatalf("light theme: macAppearance() = %v, want Aqua", macAppearance())
	}

	appTheme = "dark"
	if windowTheme() != windows.Dark {
		t.Fatalf("dark theme: windowTheme() = %v, want Dark", windowTheme())
	}
	if macAppearance() != mac.NSAppearanceNameDarkAqua {
		t.Fatalf("dark theme: macAppearance() = %v, want DarkAqua", macAppearance())
	}

	appTheme = ""
	if windowTheme() != windows.Dark || macAppearance() != mac.NSAppearanceNameDarkAqua {
		t.Fatal("empty theme must fall back to the dark presentation")
	}
}

func TestWindowBackground(t *testing.T) {
	t.Cleanup(func() { appBackground = "#050505" })

	appBackground = "#F5F5F5"
	if got := windowBackground(); *got != (options.RGBA{R: 245, G: 245, B: 245, A: 255}) {
		t.Fatalf("windowBackground() = %+v, want 245,245,245", *got)
	}
	appBackground = "not-a-color"
	if got := windowBackground(); *got != (options.RGBA{R: 5, G: 5, B: 5, A: 255}) {
		t.Fatalf("invalid background must fall back to #050505, got %+v", *got)
	}
}
