package theme

import (
	"image/color"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// DefaultThemeID is the default welcoming pastel theme.
const DefaultThemeID = "catppuccin-mocha"

// Palette defines a complete UI + embedded terminal color scheme.
type Palette struct {
	ID       string
	Name     string
	Subtitle string
	IsLight  bool

	Crust    lipgloss.Color // Layer 0: App canvas / main workspace background
	Mantle   lipgloss.Color // Layer 1: Left sidebar & right detail panel
	Base     lipgloss.Color // Layer 2: Elevated cards, search bar, modals, dropdowns
	Surface0 lipgloss.Color // Active/hover highlight & subtle borders
	Surface1 lipgloss.Color // Stronger borders
	Mauve    lipgloss.Color // Secondary accent
	Blue     lipgloss.Color // Primary focus & CTA accent
	Sky      lipgloss.Color // Frost / cyan accent
	Text     lipgloss.Color // Primary text
	Subtext0 lipgloss.Color // Secondary labels
	Overlay1 lipgloss.Color // Muted metadata & keyhints
	Green    lipgloss.Color // Active / success
	Yellow   lipgloss.Color // Connecting / warning
	Peach    lipgloss.Color // Warm accent
	Red      lipgloss.Color // Error / danger

	TermBG string     // Default embedded terminal background hex
	TermFG string     // Default embedded terminal foreground hex
	ANSI   [16]string // Standard 16 ANSI colors for embedded VT emulator
}

// Themes lists all curated Termius-inspired themes (friendly dark & crisp light).
var Themes = []Palette{
	{
		ID:       "catppuccin-mocha",
		Name:     "Catppuccin Mocha",
		Subtitle: "Soft pastel dark (default)",
		Crust:    "#11111b",
		Mantle:   "#181825",
		Base:     "#1e1e2e",
		Surface0: "#363a4f",
		Surface1: "#585b70",
		Mauve:    "#cba6f7",
		Blue:     "#89b4fa",
		Sky:      "#89dceb",
		Text:     "#cdd6f4",
		Subtext0: "#a6adc8",
		Overlay1: "#7f849c",
		Green:    "#a6e3a1",
		Yellow:   "#f9e2af",
		Peach:    "#fab387",
		Red:      "#f38ba8",
		TermBG:   "#1e1e2e",
		TermFG:   "#cdd6f4",
		ANSI: [16]string{
			"#45475a", "#f38ba8", "#a6e3a1", "#f9e2af",
			"#89b4fa", "#f5c2e7", "#94e2d5", "#bac2de",
			"#585b70", "#f38ba8", "#a6e3a1", "#f9e2af",
			"#89b4fa", "#f5c2e7", "#94e2d5", "#a6adc8",
		},
	},
	{
		ID:       "catppuccin-latte",
		Name:     "Catppuccin Latte",
		Subtitle: "Warm, clean daylight light",
		IsLight:  true,
		Crust:    "#dce0e8",
		Mantle:   "#e6e9ef",
		Base:     "#eff1f5",
		Surface0: "#ccd0da",
		Surface1: "#bcc0cc",
		Mauve:    "#8839ef",
		Blue:     "#1e66f5",
		Sky:      "#04a5e5",
		Text:     "#4c4f69",
		Subtext0: "#5c5f77",
		Overlay1: "#6c6f85",
		Green:    "#40a02b",
		Yellow:   "#df8e1d",
		Peach:    "#fe640b",
		Red:      "#d20f39",
		TermBG:   "#eff1f5",
		TermFG:   "#4c4f69",
		ANSI: [16]string{
			"#5c5f77", "#d20f39", "#40a02b", "#df8e1d",
			"#1e66f5", "#ea76cb", "#179299", "#acb0be",
			"#6c6f85", "#d20f39", "#40a02b", "#df8e1d",
			"#1e66f5", "#ea76cb", "#179299", "#bcc0cc",
		},
	},
	{
		ID:       "tokyo-night",
		Name:     "Tokyo Night",
		Subtitle: "Calm indigo & soft sky",
		Crust:    "#13141c",
		Mantle:   "#16161e",
		Base:     "#1a1b26",
		Surface0: "#292e42",
		Surface1: "#414868",
		Mauve:    "#bb9af7",
		Blue:     "#7aa2f7",
		Sky:      "#7dcfff",
		Text:     "#c0caf5",
		Subtext0: "#a9b1d6",
		Overlay1: "#6e78a3",
		Green:    "#9ece6a",
		Yellow:   "#e0af68",
		Peach:    "#ff9e64",
		Red:      "#f7768e",
		TermBG:   "#1a1b26",
		TermFG:   "#c0caf5",
		ANSI: [16]string{
			"#15161e", "#f7768e", "#9ece6a", "#e0af68",
			"#7aa2f7", "#bb9af7", "#7dcfff", "#a9b1d6",
			"#414868", "#f7768e", "#9ece6a", "#e0af68",
			"#7aa2f7", "#bb9af7", "#7dcfff", "#c0caf5",
		},
	},
	{
		ID:       "nord",
		Name:     "Nord Frost",
		Subtitle: "Crisp arctic blue palette",
		Crust:    "#232831",
		Mantle:   "#292f3a",
		Base:     "#2e3440",
		Surface0: "#3b4252",
		Surface1: "#4c566a",
		Mauve:    "#b48ead",
		Blue:     "#88c0d0",
		Sky:      "#8fbcbb",
		Text:     "#eceff4",
		Subtext0: "#d8dee9",
		Overlay1: "#8592a6",
		Green:    "#a3be8c",
		Yellow:   "#ebcb8b",
		Peach:    "#d08770",
		Red:      "#bf616a",
		TermBG:   "#2e3440",
		TermFG:   "#d8dee9",
		ANSI: [16]string{
			"#3b4252", "#bf616a", "#a3be8c", "#ebcb8b",
			"#81a1c1", "#b48ead", "#88c0d0", "#e5e9f0",
			"#4c566a", "#bf616a", "#a3be8c", "#ebcb8b",
			"#81a1c1", "#b48ead", "#8fbcbb", "#eceff4",
		},
	},
	{
		ID:       "one-dark",
		Name:     "One Dark Pro",
		Subtitle: "Balanced modern studio",
		Crust:    "#1b1d23",
		Mantle:   "#21252b",
		Base:     "#282c34",
		Surface0: "#353b45",
		Surface1: "#4b5263",
		Mauve:    "#c678dd",
		Blue:     "#61afef",
		Sky:      "#56b6c2",
		Text:     "#dcdfe4",
		Subtext0: "#abb2bf",
		Overlay1: "#7f848e",
		Green:    "#98c379",
		Yellow:   "#e5c07b",
		Peach:    "#d19a66",
		Red:      "#e06c75",
		TermBG:   "#282c34",
		TermFG:   "#abb2bf",
		ANSI: [16]string{
			"#282c34", "#e06c75", "#98c379", "#e5c07b",
			"#61afef", "#c678dd", "#56b6c2", "#abb2bf",
			"#5c6370", "#e06c75", "#98c379", "#e5c07b",
			"#61afef", "#c678dd", "#56b6c2", "#ffffff",
		},
	},
	{
		ID:       "dracula",
		Name:     "Dracula Soft",
		Subtitle: "Friendly twilight purple",
		Crust:    "#191a21",
		Mantle:   "#21222c",
		Base:     "#282a36",
		Surface0: "#383a59",
		Surface1: "#4e5178",
		Mauve:    "#bd93f9",
		Blue:     "#8be9fd",
		Sky:      "#9aedfe",
		Text:     "#f8f8f2",
		Subtext0: "#cfcfe6",
		Overlay1: "#8b92b8",
		Green:    "#50fa7b",
		Yellow:   "#f1fa8c",
		Peach:    "#ffb86c",
		Red:      "#ff6e6e",
		TermBG:   "#282a36",
		TermFG:   "#f8f8f2",
		ANSI: [16]string{
			"#21222c", "#ff5555", "#50fa7b", "#f1fa8c",
			"#bd93f9", "#ff79c6", "#8be9fd", "#f8f8f2",
			"#6272a4", "#ff6e6e", "#69ff94", "#ffffa5",
			"#d6acff", "#ff92df", "#a4ffff", "#ffffff",
		},
	},
	{
		ID:       "gruvbox-warm",
		Name:     "Gruvbox Warm",
		Subtitle: "Cozy earthy retro tones",
		Crust:    "#1d2021",
		Mantle:   "#242424",
		Base:     "#282828",
		Surface0: "#3c3836",
		Surface1: "#504945",
		Mauve:    "#d3869b",
		Blue:     "#83a598",
		Sky:      "#8ec07c",
		Text:     "#ebdbb2",
		Subtext0: "#d5c4a1",
		Overlay1: "#a89984",
		Green:    "#b8bb26",
		Yellow:   "#fabd2f",
		Peach:    "#fe8019",
		Red:      "#fb4934",
		TermBG:   "#282828",
		TermFG:   "#ebdbb2",
		ANSI: [16]string{
			"#282828", "#cc241d", "#98971a", "#d79921",
			"#458588", "#b16286", "#689d6a", "#a89984",
			"#928374", "#fb4934", "#b8bb26", "#fabd2f",
			"#83a598", "#d3869b", "#8ec07c", "#ebdbb2",
		},
	},
	{
		ID:       "everforest",
		Name:     "Everforest",
		Subtitle: "Gentle sage & forest warmth",
		Crust:    "#232a2e",
		Mantle:   "#293136",
		Base:     "#2d353b",
		Surface0: "#3d484d",
		Surface1: "#4f585e",
		Mauve:    "#d699b6",
		Blue:     "#7fbbb3",
		Sky:      "#83c092",
		Text:     "#d3c6aa",
		Subtext0: "#b8b099",
		Overlay1: "#859289",
		Green:    "#a7c080",
		Yellow:   "#dbbc7f",
		Peach:    "#e69875",
		Red:      "#e67e80",
		TermBG:   "#2d353b",
		TermFG:   "#d3c6aa",
		ANSI: [16]string{
			"#343f44", "#e67e80", "#a7c080", "#dbbc7f",
			"#7fbbb3", "#d699b6", "#83c092", "#d3c6aa",
			"#56635f", "#e67e80", "#a7c080", "#dbbc7f",
			"#7fbbb3", "#d699b6", "#83c092", "#e8dfc6",
		},
	},
	{
		ID:       "solarized-light",
		Name:     "Solarized Light",
		Subtitle: "Soft cream paper daylight",
		IsLight:  true,
		Crust:    "#e8e1ce",
		Mantle:   "#eee8d5",
		Base:     "#fdf6e3",
		Surface0: "#dfd8c3",
		Surface1: "#ccc4ad",
		Mauve:    "#6c71c4",
		Blue:     "#268bd2",
		Sky:      "#2aa198",
		Text:     "#46565c",
		Subtext0: "#586e75",
		Overlay1: "#839496",
		Green:    "#859900",
		Yellow:   "#b58900",
		Peach:    "#cb4b16",
		Red:      "#dc322f",
		TermBG:   "#fdf6e3",
		TermFG:   "#586e75",
		ANSI: [16]string{
			"#073642", "#dc322f", "#859900", "#b58900",
			"#268bd2", "#d33682", "#2aa198", "#eee8d5",
			"#002b36", "#cb4b16", "#586e75", "#657b83",
			"#839496", "#6c71c4", "#93a1a1", "#fdf6e3",
		},
	},
}

var currentPalette = Themes[0]

// Active color tokens (updated whenever Apply is called).
var (
	Crust    = currentPalette.Crust
	Mantle   = currentPalette.Mantle
	Base     = currentPalette.Base
	Surface0 = currentPalette.Surface0
	Surface1 = currentPalette.Surface1
	Mauve    = currentPalette.Mauve
	Blue     = currentPalette.Blue
	Sky      = currentPalette.Sky
	Text     = currentPalette.Text
	Subtext0 = currentPalette.Subtext0
	Overlay1 = currentPalette.Overlay1
	Green    = currentPalette.Green
	Yellow   = currentPalette.Yellow
	Peach    = currentPalette.Peach
	Red      = currentPalette.Red
)

// Shared Lip Gloss styles rebuilt whenever Apply is called.
var (
	CanvasBg             lipgloss.Style
	PanelBg              lipgloss.Style
	DividerStyle         lipgloss.Style
	CanvasDividerStyle   lipgloss.Style
	BrandStyle           lipgloss.Style
	VersionStyle         lipgloss.Style
	BorderActive         lipgloss.Style
	BorderInactive       lipgloss.Style
	NavBoxStyle          lipgloss.Style
	WinterBoxStyle       lipgloss.Style
	SidebarItem          lipgloss.Style
	SidebarItemSelected  lipgloss.Style
	SidebarBadge         lipgloss.Style
	SidebarBadgeSelected lipgloss.Style
	SectionTitle         lipgloss.Style
	TableHeader          lipgloss.Style
	TableSeparator       lipgloss.Style
	RowNormal            lipgloss.Style
	RowSelected          lipgloss.Style
	RowMuted             lipgloss.Style
	TagPill              lipgloss.Style
	ActionPill           lipgloss.Style
	ActionBarPill        lipgloss.Style
	ActionBarPrimaryPill lipgloss.Style
	SearchPill           lipgloss.Style
	SearchPillActive     lipgloss.Style
	SearchBarBlurred     lipgloss.Style
	SearchBarFocused     lipgloss.Style
	StatusActive         lipgloss.Style
	StatusStarting       lipgloss.Style
	StatusStopped        lipgloss.Style
	StatusError          lipgloss.Style
	InspectorTitle       lipgloss.Style
	InspectorLabel       lipgloss.Style
	InspectorValue       lipgloss.Style
	InspectorMuted       lipgloss.Style
	MiniCard             lipgloss.Style
	DropdownBox          lipgloss.Style
	PrimaryConnectBtn    lipgloss.Style
	ModalBox             lipgloss.Style
	ModalTitle           lipgloss.Style
	InputLabel           lipgloss.Style
	InputHint            lipgloss.Style
	ButtonActive         lipgloss.Style
	ButtonDanger         lipgloss.Style
	ButtonInactive       lipgloss.Style
	ToastSuccess         lipgloss.Style
	ToastError           lipgloss.Style
	ToastInfo            lipgloss.Style
	KeyHintKey           lipgloss.Style
	KeyHintDesc          lipgloss.Style
	FooterBar            lipgloss.Style
	TopBarBg             lipgloss.Style
	TabActive            lipgloss.Style
	TabInactive          lipgloss.Style
	TabPlus              lipgloss.Style
	CardNormal           lipgloss.Style
	CardSelected         lipgloss.Style
	FormSectionHeader    lipgloss.Style
	InputBoxBlurred      lipgloss.Style
	InputBoxFocused      lipgloss.Style
)

func init() {
	Apply(DefaultThemeID)
}

// Current returns the active Palette.
func Current() Palette {
	return currentPalette
}

// Lookup finds a theme by ID (case-insensitive).
func Lookup(id string) (Palette, bool) {
	want := strings.ToLower(strings.TrimSpace(id))
	for _, p := range Themes {
		if p.ID == want {
			return p, true
		}
	}
	return Themes[0], false
}

// IndexOf returns the index of theme id in Themes (0 if not found).
func IndexOf(id string) int {
	want := strings.ToLower(strings.TrimSpace(id))
	for i, p := range Themes {
		if p.ID == want {
			return i
		}
	}
	return 0
}

// Apply activates the named theme (falling back to DefaultThemeID if unknown)
// and rebuilds every shared Lip Gloss style and OS icon color.
func Apply(id string) Palette {
	p, ok := Lookup(id)
	if !ok {
		p = Themes[0]
	}
	currentPalette = p

	Crust = p.Crust
	Mantle = p.Mantle
	Base = p.Base
	Surface0 = p.Surface0
	Surface1 = p.Surface1
	Mauve = p.Mauve
	Blue = p.Blue
	Sky = p.Sky
	Text = p.Text
	Subtext0 = p.Subtext0
	Overlay1 = p.Overlay1
	Green = p.Green
	Yellow = p.Yellow
	Peach = p.Peach
	Red = p.Red

	RebuildStyles()
	return p
}

// RebuildStyles refreshes every package-level lipgloss.Style using active color tokens.
func RebuildStyles() {
	onAccent := Crust
	if currentPalette.IsLight {
		onAccent = Base
	}

	CanvasBg = lipgloss.NewStyle().
		Background(Crust).
		Foreground(Text)

	PanelBg = lipgloss.NewStyle().
		Background(Mantle).
		Foreground(Text)

	DividerStyle = lipgloss.NewStyle().
		Foreground(Surface0).
		Background(Mantle)

	CanvasDividerStyle = lipgloss.NewStyle().
		Foreground(Surface0).
		Background(Crust)

	BrandStyle = lipgloss.NewStyle().
		Foreground(Mauve).
		Background(Base).
		Bold(true)

	VersionStyle = lipgloss.NewStyle().
		Foreground(Overlay1).
		Background(Base)

	BorderActive = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Blue).
		BorderBackground(Crust).
		Background(Base)

	BorderInactive = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Surface0).
		BorderBackground(Crust).
		Background(Mantle)

	NavBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Surface0).
		BorderBackground(Mantle).
		Background(Base)

	WinterBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Surface0).
		BorderBackground(Mantle).
		Background(Base)

	SidebarItem = lipgloss.NewStyle().
		Foreground(Subtext0).
		Background(Base)

	SidebarItemSelected = lipgloss.NewStyle().
		Foreground(Text).
		Background(Surface0).
		Bold(true)

	SidebarBadge = lipgloss.NewStyle().
		Foreground(Overlay1).
		Background(Base)

	SidebarBadgeSelected = lipgloss.NewStyle().
		Foreground(Blue).
		Background(Surface0).
		Bold(true)

	SectionTitle = lipgloss.NewStyle().
		Foreground(Blue).
		Background(Base).
		Bold(true)

	TableHeader = lipgloss.NewStyle().
		Foreground(Subtext0).
		Background(Base).
		Bold(true)

	TableSeparator = lipgloss.NewStyle().
		Foreground(Surface0).
		Background(Base)

	RowNormal = lipgloss.NewStyle().
		Foreground(Text).
		Background(Base)

	RowSelected = lipgloss.NewStyle().
		Foreground(Text).
		Background(Surface0).
		Bold(true)

	RowMuted = lipgloss.NewStyle().
		Foreground(Overlay1).
		Background(Base)

	TagPill = lipgloss.NewStyle().
		Foreground(Blue).
		Background(Surface0).
		Padding(0, 1)

	ActionPill = lipgloss.NewStyle().
		Foreground(Mauve).
		Background(Surface0).
		Bold(true).
		Padding(0, 1)

	ActionBarPill = lipgloss.NewStyle().
		Foreground(Text).
		Background(Base).
		Padding(0, 1)

	ActionBarPrimaryPill = lipgloss.NewStyle().
		Foreground(onAccent).
		Background(Blue).
		Bold(true).
		Padding(0, 1)

	SearchPill = lipgloss.NewStyle().
		Foreground(Subtext0).
		Background(Base).
		Padding(0, 1)

	SearchPillActive = lipgloss.NewStyle().
		Foreground(Text).
		Background(Surface0).
		Bold(true).
		Padding(0, 1)

	SearchBarBlurred = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Surface0).
		BorderBackground(Crust).
		Background(Base).
		Foreground(Text).
		Padding(0, 1)

	SearchBarFocused = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Blue).
		BorderBackground(Crust).
		Background(Base).
		Foreground(Text).
		Padding(0, 1)

	StatusActive = lipgloss.NewStyle().
		Foreground(Green).
		Background(Base).
		Bold(true)

	StatusStarting = lipgloss.NewStyle().
		Foreground(Yellow).
		Background(Base).
		Bold(true)

	StatusStopped = lipgloss.NewStyle().
		Foreground(Overlay1).
		Background(Base)

	StatusError = lipgloss.NewStyle().
		Foreground(Red).
		Background(Base).
		Bold(true)

	InspectorTitle = lipgloss.NewStyle().
		Foreground(Mauve).
		Background(Mantle).
		Bold(true)

	InspectorLabel = lipgloss.NewStyle().
		Foreground(Subtext0).
		Background(Mantle)

	InspectorValue = lipgloss.NewStyle().
		Foreground(Text).
		Background(Mantle)

	InspectorMuted = lipgloss.NewStyle().
		Foreground(Overlay1).
		Background(Mantle)

	MiniCard = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Surface0).
		BorderBackground(Mantle).
		Background(Base).
		Foreground(Text).
		Padding(0, 1)

	DropdownBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Surface1).
		BorderBackground(Crust).
		Background(Base).
		Foreground(Text)

	PrimaryConnectBtn = lipgloss.NewStyle().
		Foreground(onAccent).
		Background(Blue).
		Bold(true).
		Align(lipgloss.Center)

	ModalBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Blue).
		BorderBackground(Crust).
		Background(Base).
		Foreground(Text).
		Padding(1, 2)

	ModalTitle = lipgloss.NewStyle().
		Foreground(Blue).
		Background(Base).
		Bold(true)

	InputLabel = lipgloss.NewStyle().
		Foreground(Blue).
		Background(Base).
		Bold(true)

	InputHint = lipgloss.NewStyle().
		Foreground(Overlay1).
		Background(Base)

	ButtonActive = lipgloss.NewStyle().
		Foreground(onAccent).
		Background(Blue).
		Bold(true).
		Padding(0, 2)

	ButtonDanger = lipgloss.NewStyle().
		Foreground(onAccent).
		Background(Red).
		Bold(true).
		Padding(0, 2)

	ButtonInactive = lipgloss.NewStyle().
		Foreground(Subtext0).
		Background(Mantle).
		Padding(0, 2)

	ToastSuccess = lipgloss.NewStyle().
		Foreground(onAccent).
		Background(Green).
		Bold(true).
		Padding(0, 1)

	ToastError = lipgloss.NewStyle().
		Foreground(onAccent).
		Background(Red).
		Bold(true).
		Padding(0, 1)

	ToastInfo = lipgloss.NewStyle().
		Foreground(onAccent).
		Background(Blue).
		Bold(true).
		Padding(0, 1)

	KeyHintKey = lipgloss.NewStyle().
		Foreground(Blue).
		Background(Mantle).
		Bold(true)

	KeyHintDesc = lipgloss.NewStyle().
		Foreground(Subtext0).
		Background(Mantle)

	FooterBar = lipgloss.NewStyle().
		Background(Mantle).
		Foreground(Subtext0)

	TopBarBg = lipgloss.NewStyle().
		Background(Mantle).
		Foreground(Subtext0)

	TabActive = lipgloss.NewStyle().
		Background(Surface0).
		Foreground(Text).
		Bold(true).
		Padding(0, 1)

	TabInactive = lipgloss.NewStyle().
		Background(Mantle).
		Foreground(Subtext0).
		Padding(0, 1)

	TabPlus = lipgloss.NewStyle().
		Background(Mantle).
		Foreground(Blue).
		Bold(true).
		Padding(0, 1)

	CardNormal = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Surface0).
		BorderBackground(Crust).
		Background(Base).
		Foreground(Text).
		Padding(1, 2)

	CardSelected = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Blue).
		BorderBackground(Crust).
		Background(Surface0).
		Foreground(Text).
		Padding(1, 2)

	FormSectionHeader = lipgloss.NewStyle().
		Foreground(Blue).
		Background(Base).
		Bold(true)

	InputBoxBlurred = lipgloss.NewStyle().
		Foreground(Text).
		Background(Mantle).
		Padding(0, 1)

	InputBoxFocused = lipgloss.NewStyle().
		Foreground(Text).
		Background(Surface0).
		Padding(0, 1)

	refreshOSColors()
}

// SpaceBg renders n spaces carrying an explicit background color.
func SpaceBg(bg lipgloss.Color, n int) string {
	if n <= 0 {
		return ""
	}
	return lipgloss.NewStyle().Background(bg).Render(strings.Repeat(" ", n))
}

// ParseHexColor converts a "#rrggbb" hex string to color.RGBA.
func ParseHexColor(hex string) (color.RGBA, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return color.RGBA{}, false
	}
	hexByte := func(i int) (uint8, bool) {
		var v uint8
		for j := 0; j < 2; j++ {
			c := s[i+j]
			var d uint8
			switch {
			case c >= '0' && c <= '9':
				d = c - '0'
			case c >= 'a' && c <= 'f':
				d = c - 'a' + 10
			case c >= 'A' && c <= 'F':
				d = c - 'A' + 10
			default:
				return 0, false
			}
			v = (v << 4) | d
		}
		return v, true
	}
	r, ok1 := hexByte(0)
	g, ok2 := hexByte(2)
	b, ok3 := hexByte(4)
	if !ok1 || !ok2 || !ok3 {
		return color.RGBA{}, false
	}
	return color.RGBA{R: r, G: g, B: b, A: 0xff}, true
}
