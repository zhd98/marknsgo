package app

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// storageDir resolves where marknsgo keeps its own data (settings,
// recent files). Portable mode prefers a `marknsgo-data` folder beside
// the executable (or beside the .app bundle's Contents, so macOS bundles
// stay clean) when that folder is writable; otherwise it falls back to
// the per-user config directory. Nothing else on the system is touched.
func storageDir() string {
	if exe, err := os.Executable(); err == nil && exe != "" {
		dir := filepath.Dir(exe)
		// Inside a macOS .app bundle, Contents/MacOS/<exe>:
		// keep data in the bundle root's sibling, not inside Contents/MacOS.
		if filepath.Base(dir) == "MacOS" {
			contents := filepath.Dir(dir)
			dir = filepath.Dir(contents) // the .app folder itself
		}
		if portable := filepath.Join(dir, "marknsgo-data"); writableDir(portable) {
			return portable
		}
	}
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		return filepath.Join(cfg, "marknsgo")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".marknsgo")
	}
	return "marknsgo-data"
}

func writableDir(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	probe := filepath.Join(dir, ".writable-probe")
	f, err := os.Create(probe)
	if err != nil {
		return false
	}
	_ = f.Close()
	_ = os.Remove(probe)
	return true
}

// Settings are the app's persisted preferences, stored as JSON in the
// storage dir. Fields carry friendly defaults via DefaultSettings.
type Settings struct {
	FontFamily  string `json:"fontFamily"`
	FontSize    int    `json:"fontSize"` // points, 12..24
	Theme       string `json:"theme"`    // "system" | "light" | "dark"
	AutoSave    bool   `json:"autoSave"`
	ShowFiles   bool   `json:"showFiles"`
	ShowOutline bool   `json:"showOutline"`
	SourceMode  bool   `json:"sourceMode"`
	// LastFolder is where file pickers start; empty = user home.
	LastFolder string `json:"lastFolder"`
	Recent     []RecentFile `json:"recent,omitempty"`
}

type RecentFile struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

// DefaultSettings returns first-run preferences.
func DefaultSettings() Settings {
	return Settings{
		FontFamily:  "Serif",
		FontSize:    16,
		Theme:       "system",
		AutoSave:    true,
		ShowFiles:   true,
		ShowOutline: true,
	}
}

func settingsPath(dir string) string { return filepath.Join(dir, "settings.json") }

// LoadSettings reads settings from dir, returning defaults on any error.
func LoadSettings(dir string) Settings {
	s := DefaultSettings()
	raw, err := os.ReadFile(settingsPath(dir))
	if err != nil {
		return s
	}
	_ = json.Unmarshal(raw, &s) // partial files keep defaults for missing fields
	if s.FontSize < 10 || s.FontSize > 32 {
		s.FontSize = 16
	}
	switch s.Theme {
	case "light", "dark", "system":
	default:
		s.Theme = "system"
	}
	return s
}

// SaveSettings writes settings to dir, creating it when needed.
func SaveSettings(dir string, s Settings) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := settingsPath(dir) + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, settingsPath(dir))
}
