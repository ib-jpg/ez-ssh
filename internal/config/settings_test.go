package config

import "testing"

func TestSettingsRoundTrip(t *testing.T) {
	dir := t.TempDir()

	// Missing settings file returns empty struct safely.
	got := LoadSettings(dir)
	if got.Theme != "" {
		t.Fatalf("expected empty default theme, got %q", got.Theme)
	}

	want := Settings{Theme: "tokyo-night"}
	if err := SaveSettings(dir, want); err != nil {
		t.Fatalf("SaveSettings error: %v", err)
	}
	got = LoadSettings(dir)
	if got.Theme != want.Theme {
		t.Fatalf("LoadSettings.Theme = %q, want %q", got.Theme, want.Theme)
	}
}
