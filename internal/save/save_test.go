//go:build !js

package save

import (
	"os"
	"testing"
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	want := State{
		Stage:      2,
		Score:      14800,
		HighScore:  20000,
		Coins:      37,
		Lives:      4,
		TimeLeft:   285.5,
		PlayerX:    512.25,
		PlayerY:    216,
		PowerState: 2,
		CameraX:    320,
		CameraLock: false,
		UsedBlocks: []string{"11:6", "13:6"},
		Broken:     []string{"40:6"},
		TakenCoins: []string{"42:10"},
	}

	if err := Write(want); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	got, err := Read()
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if got.Stage != want.Stage || got.Score != want.Score || got.PowerState != want.PowerState || len(got.UsedBlocks) != 2 {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}
