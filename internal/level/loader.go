package level

import (
	"encoding/json"
	"fmt"

	"github.com/KeatonSu/super-mario-go/assets"
)

const TotalStages = 3

// Load reads and parses the embedded JSON definition for a given 1-based stage ID.
func Load(stageID int) (*Data, error) {
	path := fmt.Sprintf("levels/stage%d.json", stageID)
	raw, err := assets.FS.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read stage %d (%s): %w", stageID, path, err)
	}
	var data Data
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("unmarshal stage %d: %w", stageID, err)
	}
	if data.TimeLimit <= 0 {
		data.TimeLimit = 400
	}
	if data.WidthCols <= 0 {
		return nil, fmt.Errorf("stage %d has invalid width_cols", stageID)
	}
	return &data, nil
}
