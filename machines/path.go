package machines

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnvMachinesPath overrides the registry location. The name is camp's.
const EnvMachinesPath = "CAMP_MACHINES_PATH"

// ErrNoHome is returned when no override, XDG_CONFIG_HOME or home directory
// resolves, so the registry is never read from a working-directory-relative path.
var ErrNoHome = errors.New("resolve machines file path: set HOME, XDG_CONFIG_HOME, or CAMP_MACHINES_PATH")

// DefaultPath returns the machines.yaml path with camp's precedence.
func DefaultPath() (string, error) {
	if override := os.Getenv(EnvMachinesPath); override != "" {
		return override, nil
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "obey", "machines.yaml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNoHome, err)
	}
	if strings.TrimSpace(home) == "" {
		return "", ErrNoHome
	}
	return filepath.Join(home, ".obey", "machines.yaml"), nil
}
