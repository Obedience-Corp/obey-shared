package machines

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"gopkg.in/yaml.v3"
)

// Load reads the registry at path. A missing file is an empty registry, not an
// error. Unknown keys are ignored so a file written by a newer camp still loads.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &File{Version: CurrentVersion}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read machines file %s: %w", path, err)
	}
	return Decode(data)
}

// Decode parses machines.yaml bytes. It does no filesystem access.
func Decode(data []byte) (*File, error) {
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse machines file: %w", err)
	}
	return &f, nil
}
