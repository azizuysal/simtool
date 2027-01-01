package simulator

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2/styles"
)

// resetChromaInit clears the cached chroma state so initChromaStyle
// runs its body again on the next call. Only valid in tests that do
// not run in parallel.
func resetChromaInit(t *testing.T) {
	t.Helper()
	styleMutex.Lock()
	prevStyle := chromaStyle
	prevFormatter := termFormatter
	prevInitialized := styleInitialized

	styleInitialized = false
	chromaStyle = nil
	termFormatter = nil
	styleMutex.Unlock()

	t.Cleanup(func() {
		styleMutex.Lock()
		styleInitialized = prevInitialized
		chromaStyle = prevStyle
		termFormatter = prevFormatter
		styleMutex.Unlock()
	})
}

// captureLog redirects the stdlib logger output to a buffer for the
// duration of the test, so callers can assert on log messages produced
// during initChromaStyle.
func captureLog(t *testing.T) *strings.Builder {
	t.Helper()
	buf := &strings.Builder{}
	prev := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prev)
		log.SetFlags(prevFlags)
	})
	return buf
}

// writeConfig writes a config.toml under an XDG_CONFIG_HOME-rooted
// simtool directory and points XDG_CONFIG_HOME there. Returns the path.
func writeConfig(t *testing.T, body string) string {
	t.Helper()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	dir := filepath.Join(xdg, "simtool")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestInitChromaStyle_BrokenConfigLogsErrorAndUsesDefaults(t *testing.T) {
	// An unparseable config.toml causes config.Load to return
	// (defaults, error). initChromaStyle must surface the error via the
	// log package and still leave chromaStyle populated (non-nil).
	writeConfig(t, "this is not [ valid toml")
	resetChromaInit(t)
	buf := captureLog(t)

	initChromaStyle()

	if chromaStyle == nil {
		t.Fatal("chromaStyle is nil after init with broken config; want a usable style")
	}
	out := buf.String()
	if !strings.Contains(out, "config load failed") {
		t.Errorf("log output = %q, want it to mention 'config load failed'", out)
	}
}

func TestInitChromaStyle_ReportsInvalidTheme(t *testing.T) {
	t.Setenv("SIMTOOL_THEME_MODE", "dark")
	body := `
[theme]
mode = "dark"
dark_theme = "does-not-exist-theme-xyz"
`
	writeConfig(t, body)
	resetChromaInit(t)
	buf := captureLog(t)

	initChromaStyle()

	if chromaStyle == nil {
		t.Fatal("chromaStyle is nil after init; want github-dark fallback")
	}
	githubDark := styles.Get("github-dark")
	if chromaStyle != githubDark {
		t.Errorf("chromaStyle = %v, want github-dark fallback %v", chromaStyle, githubDark)
	}
	out := buf.String()
	if !strings.Contains(out, `theme.dark_theme: "does-not-exist-theme-xyz"`) || !strings.Contains(out, "invalid config") {
		t.Errorf("log output = %q, want it to mention the missing theme name", out)
	}
}

func TestInitChromaStyle_ValidThemeIsSelected(t *testing.T) {
	body := `
[theme]
mode = "dark"
dark_theme = "monokai"
`
	writeConfig(t, body)
	resetChromaInit(t)

	initChromaStyle()

	want := styles.Get("monokai")
	if want == nil {
		t.Skip("monokai not registered in this chroma build")
	}
	if chromaStyle != want {
		t.Errorf("chromaStyle = %v, want monokai %v", chromaStyle, want)
	}
	if termFormatter == nil {
		t.Error("termFormatter is nil after init")
	}
}

func TestInitChromaStyle_SwapOffThemeDoesNotLogFallback(t *testing.T) {
	t.Setenv("SIMTOOL_THEME_MODE", "dark")
	writeConfig(t, `
[theme]
mode = "dark"
dark_theme = "swapoff"
`)
	resetChromaInit(t)
	buf := captureLog(t)

	GetSyntaxHighlightedLine("package main", ".go")

	want := styles.Get("swapoff")
	if chromaStyle != want {
		t.Errorf("chromaStyle = %v, want swapoff %v", chromaStyle, want)
	}
	if strings.Contains(buf.String(), "not found") {
		t.Errorf("log output = %q, want no fallback warning", buf.String())
	}
}

func TestReloadHighlightStyle_UpdatesCachedTheme(t *testing.T) {
	t.Setenv("SIMTOOL_THEME_MODE", "dark")
	writeConfig(t, `
[theme]
mode = "dark"
dark_theme = "monokai"
`)
	resetChromaInit(t)
	initChromaStyle()

	writeConfig(t, `
[theme]
mode = "dark"
dark_theme = "dracula"
`)
	ReloadHighlightStyle()

	want := styles.Get("dracula")
	if want == nil {
		t.Skip("dracula not registered in this chroma build")
	}
	styleMutex.RLock()
	got := chromaStyle
	styleMutex.RUnlock()
	if got != want {
		t.Errorf("chromaStyle = %v, want dracula %v", got, want)
	}
}
