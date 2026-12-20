package theme

import "testing"

func TestThemesValidAndApplyUpdatesTokens(t *testing.T) {
	if len(Themes) < 5 {
		t.Fatalf("expected curated theme list, got %d", len(Themes))
	}

	for _, p := range Themes {
		if p.ID == "" || p.Name == "" {
			t.Fatalf("theme missing ID/Name: %+v", p)
		}
		if _, ok := ParseHexColor(p.TermBG); !ok {
			t.Fatalf("theme %s invalid TermBG %q", p.ID, p.TermBG)
		}
		if _, ok := ParseHexColor(p.TermFG); !ok {
			t.Fatalf("theme %s invalid TermFG %q", p.ID, p.TermFG)
		}
		for i, hx := range p.ANSI {
			if _, ok := ParseHexColor(hx); !ok {
				t.Fatalf("theme %s invalid ANSI[%d] %q", p.ID, i, hx)
			}
		}
	}

	latte := Apply("catppuccin-latte")
	if Current().ID != "catppuccin-latte" || Base != latte.Base {
		t.Fatalf("Apply(catppuccin-latte) did not update active tokens")
	}

	// Unknown ID falls back to default theme cleanly.
	def := Apply("nonexistent-theme")
	if def.ID != DefaultThemeID || Current().ID != DefaultThemeID {
		t.Fatalf("fallback theme = %q, want %q", def.ID, DefaultThemeID)
	}
}
