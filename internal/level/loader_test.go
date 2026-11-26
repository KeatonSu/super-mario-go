package level

import "testing"

func TestLoadAllStagesSchemaIntegrity(t *testing.T) {
	for id := 1; id <= TotalStages; id++ {
		d, err := Load(id)
		if err != nil {
			t.Fatalf("Load(%d) failed: %v", id, err)
		}
		if d.ID != id {
			t.Errorf("stage %d has mismatched id=%d", id, d.ID)
		}
		if d.Background == "" || d.BGM == "" {
			t.Errorf("stage %d missing background or bgm", id)
		}
		if d.Flag.Col <= 0 {
			t.Errorf("stage %d invalid flag col: %d", id, d.Flag.Col)
		}
		// Ensure every warp referenced by a pipe exists in Warps.
		warpSet := make(map[string]bool)
		for _, w := range d.Warps {
			warpSet[w.ID] = true
		}
		for _, p := range d.Pipes {
			if p.WarpID != "" && !warpSet[p.WarpID] {
				t.Errorf("stage %d pipe at col=%d references unknown warp_id=%q", id, p.Col, p.WarpID)
			}
		}
	}
}
