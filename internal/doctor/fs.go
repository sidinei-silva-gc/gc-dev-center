package doctor

import (
	"os"
	"path/filepath"
	"strings"
)

// expandHome resolve o ~ inicial que o ssh usa nos caminhos de identidade.
func expandHome(path string) string {
	if !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[2:])
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
