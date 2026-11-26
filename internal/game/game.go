package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/KeatonSu/super-mario-go/internal/asset"
	"github.com/KeatonSu/super-mario-go/internal/audio"
	"github.com/KeatonSu/super-mario-go/internal/level"
	"github.com/KeatonSu/super-mario-go/internal/save"
)

type Scene int

const (
	SceneTitle Scene = iota
	SceneStageIntro
	ScenePlaying
	ScenePaused
	ScenePipeWarp
	SceneStageClear
	SceneGameOver
	SceneVictory
)

// Game implements ebiten.Game with a clean top-level scene state machine (zero global mutable state).
type Game struct {
	assets *asset.Manager
	audio  *audio.Manager
	world  *World

	scene      Scene
	stageNum   int
	score      int
	highScore  int
	coins      int
	lives      int
	powerCarry PowerState

	tick       int
	introTimer int
	clearPhase int // 0=flag slide, 1=walk to castle, 2=time tally & wait
	clearTimer int
	warp       level.WarpDef
	warpPhase  int // 0=sink down, 1=teleport & pop up
	warpTimer  int

	toastMsg   string
	toastTimer int
}

// New creates and initializes a self-contained Super Mario game instance.
func New() (*Game, error) {
	assets, err := asset.NewManager()
	if err != nil {
		return nil, fmt.Errorf("init assets: %w", err)
	}
	audioMgr, err := audio.NewManager()
	if err != nil {
		return nil, fmt.Errorf("init audio: %w", err)
	}

	return &Game{
		assets:   assets,
		audio:    audioMgr,
		scene:    SceneTitle,
		stageNum: 1,
		lives:    3,
	}, nil
}

func (g *Game) startNewGame() {
	g.stageNum = 1
	g.score = 0
	g.coins = 0
	g.lives = 3
	g.powerCarry = PowerSmall
	g.enterStageIntro()
}

func (g *Game) enterStageIntro() {
	g.audio.StopBGM()
	g.scene = SceneStageIntro
	g.introTimer = 95 // ~1.6 seconds (or skip with Enter/Space)
}

func (g *Game) loadStage(stageNum int, power PowerState) error {
	lvl, err := level.Load(stageNum)
	if err != nil {
		return err
	}
	w := NewWorld(lvl, power, g.audio)
	g.wireWorldCallbacks(w)
	g.world = w
	g.stageNum = stageNum
	g.scene = ScenePlaying
	g.audio.PlayBGM(lvl.BGM)
	return nil
}

func (g *Game) wireWorldCallbacks(w *World) {
	w.OnAddScore = func(pts int) {
		g.score += pts
		if g.score > g.highScore {
			g.highScore = g.score
		}
	}
	w.OnAddCoin = func() {
		g.score += 200
		if g.score > g.highScore {
			g.highScore = g.score
		}
		g.coins++
		if g.coins >= 100 {
			g.coins -= 100
			g.lives++
			g.audio.PlaySFX("oneUp")
			g.showToast("1-UP!")
		}
		g.audio.PlaySFX("coin")
	}
	w.OnExtraLife = func() {
		g.lives++
		g.showToast("1-UP!")
	}
	w.OnWarp = func(wp level.WarpDef) {
		g.warp = wp
		g.warpPhase = 0
		g.warpTimer = 24
		g.scene = ScenePipeWarp
		g.audio.PlaySFX("enterTube")
	}
	w.OnFlagHit = func(_ int) {
		g.audio.StopBGM()
		if g.stageNum == level.TotalStages {
			g.audio.PlaySFX("pass2")
		} else {
			g.audio.PlaySFX("pass1")
		}
		g.world.Player.VX = 0
		g.world.Player.VY = 0
		g.world.Player.X = ColToX(float64(g.world.Level.Flag.Col)) - 6
		g.clearPhase = 0
		g.clearTimer = 0
		g.scene = SceneStageClear
	}
	w.OnPlayerDied = func() {
		g.powerCarry = PowerSmall
		g.lives--
		if g.lives <= 0 {
			g.audio.StopBGM()
			g.scene = SceneGameOver
		} else {
			g.enterStageIntro()
		}
	}
}

func (g *Game) showToast(msg string) {
	g.toastMsg = msg
	g.toastTimer = 100
}

func (g *Game) saveGame() {
	if g.world == nil {
		return
	}
	st := save.State{
		Stage:      g.stageNum,
		Score:      g.score,
		HighScore:  g.highScore,
		Coins:      g.coins,
		Lives:      g.lives,
		TimeLeft:   g.world.TimeLeft,
		PlayerX:    g.world.Player.X,
		PlayerY:    g.world.Player.Y,
		PowerState: int(g.world.Player.Power),
		CameraX:    g.world.Camera.X,
		CameraLock: g.world.Camera.Locked,
		UsedBlocks: g.world.UsedBlockIDs(),
		Broken:     g.world.BrokenBlockIDs(),
		TakenCoins: g.world.TakenCoinIDs(),
	}
	if err := save.Write(st); err != nil {
		g.showToast("SAVE FAILED")
		return
	}
	g.showToast("GAME SAVED")
}

func (g *Game) loadGame() {
	st, err := save.Read()
	if err != nil {
		g.showToast("NO SAVE FILE")
		return
	}
	if st.Stage < 1 || st.Stage > level.TotalStages {
		g.showToast("INVALID SAVE")
		return
	}
	power := PowerState(st.PowerState)
	if err := g.loadStage(st.Stage, power); err != nil {
		g.showToast("LOAD FAILED")
		return
	}
	g.score = st.Score
	if st.HighScore > g.highScore {
		g.highScore = st.HighScore
	}
	g.coins = st.Coins
	g.lives = st.Lives
	if g.lives <= 0 {
		g.lives = 3
	}
	g.powerCarry = power
	g.world.TimeLeft = st.TimeLeft
	g.world.Player.X = st.PlayerX
	g.world.Player.Y = st.PlayerY
	g.world.Camera.Snap(st.CameraX, st.CameraLock)
	g.world.ApplySavedState(st.UsedBlocks, st.Broken, st.TakenCoins)
	g.showToast("GAME LOADED")
}

// Update advances the game by one fixed tick (60 TPS).
func (g *Game) Update() error {
	g.tick++
	if g.toastTimer > 0 {
		g.toastTimer--
	}

	in := ReadInput()

	// Global mute toggle.
	if in.Mute {
		if g.audio.ToggleMute() {
			g.showToast("AUDIO MUTED")
		} else {
			g.showToast("AUDIO ON")
		}
	}

	switch g.scene {
	case SceneTitle:
		if in.Confirm {
			g.startNewGame()
		} else if in.Load {
			g.loadGame()
		}

	case SceneStageIntro:
		g.introTimer--
		if g.introTimer <= 0 || in.Confirm {
			if err := g.loadStage(g.stageNum, g.powerCarry); err != nil {
				return err
			}
		}

	case ScenePlaying:
		if in.Pause {
			g.scene = ScenePaused
			g.showToast("PAUSED")
			return nil
		}
		if in.Save {
			g.saveGame()
		}
		if in.Load {
			g.loadGame()
			return nil
		}
		if in.Restart {
			g.enterStageIntro()
			return nil
		}
		g.world.Update(in)

	case ScenePaused:
		if in.Pause || in.Confirm {
			g.scene = ScenePlaying
			g.showToast("RESUMED")
		} else if in.Save {
			g.saveGame()
		} else if in.Load {
			g.loadGame()
		}

	case ScenePipeWarp:
		g.updatePipeWarp()

	case SceneStageClear:
		g.updateStageClear()

	case SceneGameOver, SceneVictory:
		if in.Confirm {
			g.startNewGame()
		}
	}

	return nil
}

func (g *Game) updatePipeWarp() {
	if g.world == nil {
		g.scene = ScenePlaying
		return
	}
	if g.warpPhase == 0 {
		// Smoothly slide Mario down into pipe.
		g.world.Player.Y += 1.0
		g.warpTimer--
		if g.warpTimer <= 0 {
			// Teleport to destination.
			g.world.Player.X = ColToX(g.warp.DestCol)
			g.world.Player.Y = RowToY(g.warp.DestRow) - (g.world.Player.H - 16)
			g.world.Player.VX = 0
			g.world.Player.VY = 0
			if g.warp.LockCamera {
				g.world.Camera.Snap(ColToX(float64(g.warp.CameraXCol)), true)
			} else {
				g.world.Camera.Snap(ColToX(float64(g.warp.CameraXCol)), false)
			}
			g.warpPhase = 1
			g.warpTimer = 14
		}
	} else {
		g.warpTimer--
		if g.warpTimer <= 0 {
			g.scene = ScenePlaying
		}
	}
}

func (g *Game) updateStageClear() {
	w := g.world
	if w == nil {
		return
	}
	w.updateVFX()

	flagBottomY := RowToY(4)
	groundY := RowToY(3) - (w.Player.H - 16)
	doorX := ColToX(float64(w.Level.Flag.CastleDoorCol))

	switch g.clearPhase {
	case 0: // Slide flag & Mario down pole
		flagDone := true
		if w.FlagY < flagBottomY {
			w.FlagY += 2.6
			if w.FlagY > flagBottomY {
				w.FlagY = flagBottomY
			}
			flagDone = false
		}
		marioDone := true
		if w.Player.Y < groundY {
			w.Player.Y += 2.6
			if w.Player.Y > groundY {
				w.Player.Y = groundY
			}
			marioDone = false
		}
		if flagDone && marioDone {
			w.Player.OnGround = true
			w.Player.FacingRight = true
			g.clearPhase = 1
		}

	case 1: // Walk into castle door
		w.Player.VX = 1.6
		w.Player.X += w.Player.VX
		w.Player.AnimTick++
		if w.Player.AnimTick%6 == 0 {
			w.Player.WalkFrame = (w.Player.WalkFrame + 1) % 3
		}
		w.Camera.Follow(w.Player.X)
		if w.Player.X >= doorX {
			w.Player.Hidden = true
			g.clearPhase = 2
			g.clearTimer = 110
		}

	case 2: // Convert remaining time to bonus points, then advance stage
		if w.TimeLeft > 1 {
			step := math.Min(w.TimeLeft, 6)
			w.TimeLeft -= step
			g.score += int(step) * 50
			if g.score > g.highScore {
				g.highScore = g.score
			}
		} else {
			w.TimeLeft = 0
			g.clearTimer--
			if g.clearTimer <= 0 {
				g.powerCarry = w.Player.Power
				if g.stageNum < level.TotalStages {
					g.stageNum++
					g.enterStageIntro()
				} else {
					g.scene = SceneVictory
				}
			}
		}
	}
}

// Draw renders the current scene into the 400x280 pixel-perfect logical canvas.
func (g *Game) Draw(screen *ebiten.Image) {
	switch g.scene {
	case SceneTitle:
		DrawTitleScreen(screen, g.assets, g.highScore, g.tick)

	case SceneStageIntro:
		DrawStageIntro(screen, g.assets, g.score, g.coins, g.stageNum, g.lives)

	case ScenePlaying, ScenePaused, ScenePipeWarp, SceneStageClear:
		if g.world != nil {
			g.world.Draw(screen, g.assets)
			DrawHUD(
				screen,
				g.assets,
				g.score,
				g.coins,
				g.stageNum,
				int(math.Ceil(g.world.TimeLeft)),
				g.world.Player.Power,
				g.world.Player.StarTimer,
				g.audio.IsMuted(),
				true,
			)
		}
		if g.scene == ScenePaused {
			drawPanel(screen, 110, 102, 180, 68)
			ebitenutil.DebugPrintAt(screen, "PAUSED", 180, 114)
			ebitenutil.DebugPrintAt(screen, "P / ENTER : RESUME", 138, 134)
			ebitenutil.DebugPrintAt(screen, "F5/K SAVE   F9/L LOAD", 130, 148)
		}

	case SceneGameOver:
		DrawEndScreen(screen, g.assets, false, g.score, g.highScore, g.tick)

	case SceneVictory:
		DrawEndScreen(screen, g.assets, true, g.score, g.highScore, g.tick)
	}

	DrawToast(screen, g.toastMsg, g.toastTimer)
}

// Layout returns the fixed crisp logical resolution (Ebitengine automatically scales to window).
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}
