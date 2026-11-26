//go:build !js

package save

import (
	"encoding/json"
	"fmt"
	"os"
)

const saveFileName = "mario_save.json"

// Write persists the game snapshot to mario_save.json on desktop platforms.
func Write(st State) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal save state: %w", err)
	}
	if err := os.WriteFile(saveFileName, raw, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", saveFileName, err)
	}
	return nil
}

// Read loads the saved game snapshot from mario_save.json.
func Read() (State, error) {
	var st State
	raw, err := os.ReadFile(saveFileName)
	if err != nil {
		return st, fmt.Errorf("read %s: %w", saveFileName, err)
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		return st, fmt.Errorf("unmarshal %s: %w", saveFileName, err)
	}
	return st, nil
}
