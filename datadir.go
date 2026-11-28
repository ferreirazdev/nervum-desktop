package main

import (
	"os"
	"path/filepath"
)

// dataDirectory resolve o diretório onde o banco SQLite local é guardado,
// seguindo a convenção de cada sistema operacional (via os.UserConfigDir):
// macOS: ~/Library/Application Support/nervum-desktop
// Linux: ~/.config/nervum-desktop
// Windows: %AppData%/nervum-desktop
func dataDirectory() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "nervum-desktop"), nil
}
