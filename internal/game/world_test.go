package game

import (
	"testing"

	"github.com/KeatonSu/super-mario-go/internal/level"
)

func TestAllStagesLoadValidly(t *testing.T) {
	for id := 1; id <= level.TotalStages; id++ {
		lvl, err := level.Load(id)
		if err != nil {
			t.Fatalf("failed to load stage %d: %v", id, err)
		}
		if len(lvl.Tiles) == 0 {
			t.Errorf("stage %d has no tiles", id)
		}
		if len(lvl.Enemies) == 0 {
			t.Errorf("stage %d has no enemies", id)
		}
		w := NewWorld(lvl, PowerSmall, nil)
		if w.Player == nil {
			t.Errorf("stage %d world player is nil", id)
		}
	}
}

func TestPlayerMovementAndJump(t *testing.T) {
	lvl, err := level.Load(1)
	if err != nil {
		t.Fatalf("load stage 1: %v", err)
	}
	w := NewWorld(lvl, PowerSmall, nil)

	// Let Mario settle on the floor.
	for i := 0; i < 10; i++ {
		w.Update(InputState{})
	}
	if !w.Player.OnGround {
		t.Fatalf("expected Mario to be grounded on floor, y=%v", w.Player.Y)
	}
	startX := w.Player.X
	startY := w.Player.Y

	// Move right for 20 ticks.
	for i := 0; i < 20; i++ {
		w.Update(InputState{Right: true})
	}
	if w.Player.X <= startX+20 {
		t.Errorf("expected Mario to move right, startX=%v, now=%v", startX, w.Player.X)
	}

	// Jump and verify ascent.
	w.Update(InputState{JumpPressed: true, JumpHeld: true})
	for i := 0; i < 10; i++ {
		w.Update(InputState{JumpHeld: true})
	}
	if w.Player.Y >= startY-25 {
		t.Errorf("expected Mario to jump upward, startY=%v, now=%v", startY, w.Player.Y)
	}
}

func TestQuestionBlockPowerUpAndBrickSmash(t *testing.T) {
	lvl, err := level.Load(1)
	if err != nil {
		t.Fatalf("load stage 1: %v", err)
	}
	w := NewWorld(lvl, PowerSmall, nil)

	// Stage 1 (22, 6) is a mushroom question block.
	qTile := w.TileGrid[tileKey{col: 22, row: 6}]
	if qTile == nil || qTile.Variant != 3 || qTile.Item != "mushroom" {
		t.Fatalf("expected mushroom question block at (22,6), got %+v", qTile)
	}
	w.HitBlockFromBelow(qTile)
	if !qTile.Used || qTile.Variant != 8 {
		t.Errorf("expected question block to become used (variant 8), got used=%v variant=%d", qTile.Used, qTile.Variant)
	}
	if len(w.PowerUps) != 1 || w.PowerUps[0].Kind != PowerUpMushroom {
		t.Errorf("expected 1 Mushroom power-up, got %+v", w.PowerUps)
	}

	// Small Mario bumps a brick (21, 6) without breaking it.
	brick := w.TileGrid[tileKey{col: 21, row: 6}]
	if brick == nil || brick.Variant != 1 {
		t.Fatalf("expected brick block at (21,6)")
	}
	w.HitBlockFromBelow(brick)
	if brick.Broken {
		t.Errorf("small Mario should not smash bricks")
	}

	// Super Mario smashes the brick and spawns 4 debris shards!
	w.Player.SetPower(PowerSuper)
	w.HitBlockFromBelow(brick)
	if !brick.Broken {
		t.Errorf("super Mario should smash brick block")
	}
	if len(w.Debris) != 4 {
		t.Errorf("expected 4 brick debris pieces, got %d", len(w.Debris))
	}
}

func TestGoombaStompAndSaveStateRestore(t *testing.T) {
	lvl, err := level.Load(1)
	if err != nil {
		t.Fatalf("load stage 1: %v", err)
	}
	w := NewWorld(lvl, PowerSmall, nil)
	scored := 0
	w.OnAddScore = func(pts int) { scored += pts }

	// Place a Goomba right under descending Mario.
	g := NewGoomba(10, 3)
	g.Activated = true
	w.Enemies = []*Enemy{g}
	w.Player.X = g.X
	w.Player.Y = g.Y - 14
	w.Player.VY = 3.0

	w.Update(InputState{})
	if g.State != EnemySquashed {
		t.Errorf("expected Goomba to be squashed, got state=%v", g.State)
	}
	if scored < 200 {
		t.Errorf("expected at least 200 stomp score, got %d", scored)
	}

	// Verify save-state restoration marks used blocks and broken bricks.
	w2 := NewWorld(lvl, PowerFire, nil)
	w2.ApplySavedState([]string{"22:6"}, []string{"21:6"}, []string{"224:6"})
	if !w2.TileGrid[tileKey{col: 22, row: 6}].Used {
		t.Errorf("expected block 22:6 to be marked used")
	}
	if !w2.TileGrid[tileKey{col: 21, row: 6}].Broken {
		t.Errorf("expected brick 21:6 to be marked broken")
	}
}

func TestStage1HiddenPipeWarpDetection(t *testing.T) {
	lvl, err := level.Load(1)
	if err != nil {
		t.Fatalf("load stage 1: %v", err)
	}
	w := NewWorld(lvl, PowerSmall, nil)

	// Place Mario standing directly on top of Stage 1's hidden pipe (col=58, top_row=6).
	w.Player.X = ColToX(58.5)
	w.Player.Y = RowToY(6) - w.Player.H
	w.Player.OnGround = true

	var triggered *level.WarpDef
	w.OnWarp = func(wp level.WarpDef) {
		copyWp := wp
		triggered = &copyWp
	}

	w.Update(InputState{Down: true})
	if triggered == nil || triggered.ID != "secret_in" {
		t.Fatalf("expected secret_in warp to trigger, got %+v", triggered)
	}
}
