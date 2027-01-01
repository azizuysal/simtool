package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// validThemeModes is the set of accepted theme.mode values.
var validThemeModes = []string{"auto", "dark", "light"}

// validInitialViews is the set of accepted startup.initial_view values.
var validInitialViews = []string{"simulator_list", "all_apps"}

// Config represents the application configuration
type Config struct {
	Theme   ThemeConfig   `toml:"theme"`
	Keys    KeysConfig    `toml:"keys"`
	Startup StartupConfig `toml:"startup"`
	// Future: Display options, etc.
}

// ThemeConfig defines theme configuration
type ThemeConfig struct {
	// Force dark or light mode ("dark", "light", or "auto")
	Mode string `toml:"mode"`

	// Themes for each mode
	DarkTheme  string `toml:"dark_theme"`  // Theme to use in dark mode
	LightTheme string `toml:"light_theme"` // Theme to use in light mode
}

// StartupConfig defines startup behavior
type StartupConfig struct {
	// Initial view to show on startup: "simulator_list" (default) or "all_apps"
	InitialView string `toml:"initial_view"`
}

// Default returns the default configuration
func Default() *Config {
	return &Config{
		Theme: ThemeConfig{
			Mode:       "auto",
			DarkTheme:  "github-dark",
			LightTheme: "github",
		},
		Keys: DefaultKeys(),
		Startup: StartupConfig{
			InitialView: "simulator_list",
		},
	}
}

// Load loads configuration from the standard config path. On any
// error a usable default config is returned alongside the error so
// callers can gracefully fall back.
func Load() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return Default(), fmt.Errorf("getting config path: %w", err)
	}
	return loadFromPath(configPath)
}

// loadFromPath is the testable core of Load: it takes an explicit
// config path and returns a parsed+validated Config (or defaults +
// error).
func loadFromPath(path string) (*Config, error) {
	cfg := Default()

	// Missing file is not an error — just use defaults.
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return cfg, nil
	}

	userCfg := &Config{}
	md, err := toml.DecodeFile(path, userCfg)
	if err != nil {
		return cfg, fmt.Errorf("decoding config file: %w", err)
	}

	// Reject any keys in the file that didn't map to a struct field.
	// This catches typos (e.g. "them" instead of "theme") and keys
	// left over from an older config schema.
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, 0, len(undecoded))
		for _, k := range undecoded {
			keys = append(keys, k.String())
		}
		return cfg, fmt.Errorf("config contains unknown keys: %s", strings.Join(keys, ", "))
	}

	// Validate enum values against their allowed sets.
	if err := userCfg.Validate(); err != nil {
		return cfg, fmt.Errorf("invalid config: %w", err)
	}

	cfg.merge(userCfg)
	return cfg, nil
}

// Validate checks that a Config's enum-valued fields hold only
// accepted values. Empty strings are accepted since they fall back
// to defaults via merge().
func (c *Config) Validate() error {
	var errs []string

	if c.Theme.Mode != "" && !stringInSlice(c.Theme.Mode, validThemeModes) {
		errs = append(errs, fmt.Sprintf("theme.mode: %q is not one of %v",
			c.Theme.Mode, validThemeModes))
	}
	if c.Theme.DarkTheme != "" && !themeExists(c.Theme.DarkTheme) {
		errs = append(errs, fmt.Sprintf("theme.dark_theme: %q is not an available theme", c.Theme.DarkTheme))
	}
	if c.Theme.LightTheme != "" && !themeExists(c.Theme.LightTheme) {
		errs = append(errs, fmt.Sprintf("theme.light_theme: %q is not an available theme", c.Theme.LightTheme))
	}

	if c.Startup.InitialView != "" && !stringInSlice(c.Startup.InitialView, validInitialViews) {
		errs = append(errs, fmt.Sprintf("startup.initial_view: %q is not one of %v",
			c.Startup.InitialView, validInitialViews))
	}

	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

func themeExists(name string) bool {
	_, ok := ResolveTheme(name)
	return ok
}

func stringInSlice(s string, set []string) bool {
	for _, v := range set {
		if s == v {
			return true
		}
	}
	return false
}

// SaveExample saves an example configuration file
func SaveExample() error {
	configDir, err := getConfigDir()
	if err != nil {
		return fmt.Errorf("getting config dir: %w", err)
	}

	// Create config directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	examplePath := filepath.Join(configDir, "config.example.toml")

	file, err := os.Create(examplePath)
	if err != nil {
		return fmt.Errorf("creating example file: %w", err)
	}
	defer func() { _ = file.Close() }()

	// Write example with comments
	example := `# SimTool Configuration File
# Copy this file to config.toml and customize as needed

[theme]
# Theme mode: "auto" (default), "dark", or "light"
# - "auto": Automatically detect based on terminal
# - "dark": Always use dark theme
# - "light": Always use light theme
mode = "auto"

# Theme for dark mode (or when mode="dark")
dark_theme = "github-dark"

# Theme for light mode (or when mode="light")  
light_theme = "github"

# Run 'simtool --list-themes' to see all available themes

# Popular dark themes:
# - "github-dark" (default) - GitHub's official dark theme
# - "dracula" - popular dark theme with purple accents  
# - "monokai" - vibrant colors on dark background
# - "nord" - arctic, north-bluish color palette
# - "onedark" - Atom One Dark theme
# - "solarized-dark" - precision colors for machines and people
# - "gruvbox" - retro groove color scheme

# Popular light themes:
# - "github" (default) - GitHub's light theme
# - "solarized-light" - light variant of solarized
# - "gruvbox-light" - light variant of gruvbox
# - "tango" - GNOME Tango theme
# - "vs" - Visual Studio theme

[startup]
# Initial view to show when app starts
# Options: "simulator_list" (default) or "all_apps"
initial_view = "simulator_list"

# Set to "all_apps" to start with all apps from all simulators
# This is equivalent to using the --apps/-a command-line flag

[keys]
# Keyboard shortcuts configuration
# Each action can have multiple keys assigned
# Use key names as recognized by Bubble Tea (https://github.com/charmbracelet/bubbletea)

# Navigation keys
up = ["up", "k"]           # Move cursor up
down = ["down", "j"]       # Move cursor down
left = ["left", "h"]       # Go back / navigate left
right = ["right", "l"]     # Enter / navigate right
home = ["home"]            # Jump to first item
end = ["end"]              # Jump to last item

# Action keys
quit = ["q", "ctrl+c"]     # Quit the application
boot = [" "]               # Boot simulator (space key)
open = [" "]               # Open in Finder (space key, context-dependent)
filter = ["f"]             # Toggle filter (simulator list only)
platform = ["p"]           # Cycle all, iOS, and Android in Devices and All Apps
search = ["/"]             # Start search mode
escape = ["esc"]           # Exit search mode / cancel
enter = ["enter"]          # Select / confirm

# Search mode keys
backspace = ["backspace"]  # Delete character in search

# Examples of customization:
# - Use only arrow keys: up = ["up"], down = ["down"]
# - Use only vim keys: up = ["k"], down = ["j"]
# - Add custom keys: quit = ["q", "ctrl+c", "ctrl+d"]
# - Disable a shortcut: filter = []
`

	if _, err := file.WriteString(example); err != nil {
		return fmt.Errorf("writing example file: %w", err)
	}

	return nil
}

// GetActiveTheme returns the active theme name based on config and terminal mode
func (c *Config) GetActiveTheme() string {
	switch c.Theme.Mode {
	case "dark":
		return c.Theme.DarkTheme
	case "light":
		return c.Theme.LightTheme
	case "auto":
		fallthrough
	default:
		// Auto-detect terminal mode using live detection for dynamic switching
		if DetectTerminalDarkModeLive() {
			return c.Theme.DarkTheme
		}
		return c.Theme.LightTheme
	}
}

// merge merges user config into the default config
func (c *Config) merge(user *Config) {
	// Merge theme settings
	if user.Theme.Mode != "" {
		c.Theme.Mode = user.Theme.Mode
	}
	if user.Theme.DarkTheme != "" {
		c.Theme.DarkTheme = user.Theme.DarkTheme
	}
	if user.Theme.LightTheme != "" {
		c.Theme.LightTheme = user.Theme.LightTheme
	}

	// Merge startup settings
	if user.Startup.InitialView != "" {
		c.Startup.InitialView = user.Startup.InitialView
	}

	// Merge key settings - override whenever the user defined a key list
	// (including an explicit empty slice [] to disable a shortcut).
	if user.Keys.Up != nil {
		c.Keys.Up = user.Keys.Up
	}
	if user.Keys.Down != nil {
		c.Keys.Down = user.Keys.Down
	}
	if user.Keys.Left != nil {
		c.Keys.Left = user.Keys.Left
	}
	if user.Keys.Right != nil {
		c.Keys.Right = user.Keys.Right
	}
	if user.Keys.Home != nil {
		c.Keys.Home = user.Keys.Home
	}
	if user.Keys.End != nil {
		c.Keys.End = user.Keys.End
	}
	if user.Keys.Quit != nil {
		c.Keys.Quit = user.Keys.Quit
	}
	if user.Keys.Boot != nil {
		c.Keys.Boot = user.Keys.Boot
	}
	if user.Keys.Open != nil {
		c.Keys.Open = user.Keys.Open
	}
	if user.Keys.Filter != nil {
		c.Keys.Filter = user.Keys.Filter
	}
	if user.Keys.Platform != nil {
		c.Keys.Platform = user.Keys.Platform
	}
	if user.Keys.Search != nil {
		c.Keys.Search = user.Keys.Search
	}
	if user.Keys.Escape != nil {
		c.Keys.Escape = user.Keys.Escape
	}
	if user.Keys.Enter != nil {
		c.Keys.Enter = user.Keys.Enter
	}
	if user.Keys.Backspace != nil {
		c.Keys.Backspace = user.Keys.Backspace
	}
}

// getConfigDir returns the configuration directory path
func getConfigDir() (string, error) {
	// Check XDG_CONFIG_HOME first
	if xdgConfig := os.Getenv("XDG_CONFIG_HOME"); xdgConfig != "" {
		return filepath.Join(xdgConfig, "simtool"), nil
	}

	// Fall back to ~/.config
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("getting home directory: %w", err)
	}

	return filepath.Join(home, ".config", "simtool"), nil
}

// getConfigPath returns the configuration file path
func getConfigPath() (string, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(configDir, "config.toml"), nil
}
