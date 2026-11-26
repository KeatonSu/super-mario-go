package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/KeatonSu/super-mario-go/internal/asset"
	"github.com/KeatonSu/super-mario-go/internal/audio"
	"github.com/KeatonSu/super-mario-go/internal/level"
)

type tileKey struct {
	col, row int
}

// Tile is an active runtime block or floor tile in the stage grid.
type Tile struct {
	Col, Row   int
	Kind       string // "floor", "block", "platform"
	Variant    int
	Item       string
	Used       bool
	Broken     bool
	BumpOffset float64
	BumpVel    float64
}

func (t *Tile) Rect() Rect {
	return Rect{
		X: ColToX(float64(t.Col)),
		Y: RowToY(float64(t.Row)),
		W: TileSize,
		H: TileSize,
	}
}

func (t *Tile) ID() string {
	return fmt.Sprintf("%d:%d", t.Col, t.Row)
}

func (t *Tile) SpriteKey() string {
	switch t.Kind {
	case "floor":
		return fmt.Sprintf("floor%d", t.Variant)
	case "platform":
		return fmt.Sprintf("platform%d", t.Variant)
	default:
		return fmt.Sprintf("block%d", t.Variant)
	}
}

type WorldPlatform struct {
	X, Y, W, H float64
	Variant    int
	OneWay     bool
}

type WorldPipe struct {
	Col, TopRow int
	Height      int
	WarpID      string
	UpsideDown  bool
}

func (p WorldPipe) Rect() Rect {
	return Rect{
		X: ColToX(float64(p.Col)),
		Y: RowToY(float64(p.TopRow)),
		W: TileSize * 2,
		H: float64(p.Height * TileSize),
	}
}

type WorldCoin struct {
	Col, Row  int
	X, Y      float64
	Collected bool
}

func (c *WorldCoin) ID() string {
	return fmt.Sprintf("%d:%d", c.Col, c.Row)
}

func (c *WorldCoin) Bounds() Rect {
	return Rect{X: c.X + 2, Y: c.Y + 2, W: 12, H: 12}
}

// World holds the complete runtime state of an active stage.
type World struct {
	Level     *level.Data
	Audio     *audio.Manager
	Player    *Player
	Camera    *Camera
	Tiles     []*Tile
	TileGrid  map[tileKey]*Tile
	Platforms []WorldPlatform
	Pipes     []WorldPipe
	Warps     map[string]level.WarpDef
	Coins     []*WorldCoin
	Enemies   []*Enemy
	PowerUps  []*PowerUp
	Fireballs []*Fireball
	CoinPops  []*CoinPop
	Debris    []BrickDebris
	Popups    []*FloatingScore

	TimeLeft float64
	Tick     int
	FlagY    float64
	FlagHit  bool

	// Callbacks/events reported to Game scene manager.
	OnAddScore   func(pts int)
	OnAddCoin    func()
	OnExtraLife  func()
	OnWarp       func(warp level.WarpDef)
	OnFlagHit    func(bonus int)
	OnPlayerDied func()
}

// NewWorld instantiates a fresh playable stage from parsed JSON level data.
func NewWorld(lvl *level.Data, power PowerState, audioMgr *audio.Manager) *World {
	w := &World{
		Level:    lvl,
		Audio:    audioMgr,
		Player:   NewPlayer(lvl.Spawn.Col, lvl.Spawn.Row, power),
		Camera:   NewCamera(lvl.MainMaxCol),
		TileGrid: make(map[tileKey]*Tile, len(lvl.Tiles)),
		Warps:    make(map[string]level.WarpDef, len(lvl.Warps)),
		TimeLeft: lvl.TimeLimit,
		FlagY:    RowToY(lvl.Flag.FlagRow),
	}

	for _, td := range lvl.Tiles {
		t := &Tile{
			Col:     td.Col,
			Row:     td.Row,
			Kind:    td.Kind,
			Variant: td.Variant,
			Item:    td.Item,
		}
		w.Tiles = append(w.Tiles, t)
		w.TileGrid[tileKey{col: td.Col, row: td.Row}] = t
	}

	for _, pd := range lvl.Platforms {
		w.Platforms = append(w.Platforms, WorldPlatform{
			X:       ColToX(float64(pd.Col)),
			Y:       RowToY(float64(pd.Row)),
			W:       48,
			H:       8,
			Variant: pd.Variant,
			OneWay:  pd.OneWay,
		})
	}

	for _, p := range lvl.Pipes {
		w.Pipes = append(w.Pipes, WorldPipe{
			Col:        p.Col,
			TopRow:     p.TopRow,
			Height:     p.Height,
			WarpID:     p.WarpID,
			UpsideDown: p.UpsideDown,
		})
		if p.HasPiranha {
			w.Enemies = append(w.Enemies, NewPiranha(p.Col, p.TopRow))
		}
	}

	for _, wp := range lvl.Warps {
		w.Warps[wp.ID] = wp
	}

	for _, c := range lvl.Coins {
		w.Coins = append(w.Coins, &WorldCoin{
			Col: c.Col,
			Row: c.Row,
			X:   ColToX(float64(c.Col)),
			Y:   RowToY(float64(c.Row)),
		})
	}

	for _, ed := range lvl.Enemies {
		if ed.Type == "goomba" {
			w.Enemies = append(w.Enemies, NewGoomba(ed.Col, ed.Row))
		}
	}

	return w
}

// CollidesSolid returns true and the colliding solid rect for any overlapping tile, pipe, or solid platform.
func (w *World) CollidesSolid(r Rect) (bool, Rect) {
	hit, rect, _ := w.CollidesSolidWithTile(r)
	return hit, rect
}

// CollidesSolidWithTile returns collision status, rect, and the closest struck Tile (if any).
func (w *World) CollidesSolidWithTile(r Rect) (bool, Rect, *Tile) {
	// Fast O(1) spatial grid query over tiles overlapping r.
	minCol := int(math.Floor(r.X/TileSize)) - 1
	maxCol := int(math.Floor((r.X+r.W)/TileSize)) + 1
	minRow := int(math.Floor((float64(ScreenHeight)-(r.Y+r.H))/TileSize)) - 1
	maxRow := int(math.Floor((float64(ScreenHeight)-r.Y)/TileSize)) + 2

	centerX := r.X + r.W/2
	var bestTile *Tile
	var bestRect Rect
	bestDist := math.MaxFloat64

	for col := minCol; col <= maxCol; col++ {
		for row := minRow; row <= maxRow; row++ {
			t := w.TileGrid[tileKey{col: col, row: row}]
			if t == nil || t.Broken {
				continue
			}
			tr := t.Rect()
			if r.Intersects(tr) {
				dist := math.Abs((tr.X + tr.W/2) - centerX)
				if dist < bestDist {
					bestDist = dist
					bestTile = t
					bestRect = tr
				}
			}
		}
	}
	if bestTile != nil {
		return true, bestRect, bestTile
	}

	for _, p := range w.Pipes {
		pr := p.Rect()
		if r.Intersects(pr) {
			return true, pr, nil
		}
	}

	for _, plat := range w.Platforms {
		if plat.OneWay {
			continue
		}
		pr := Rect{X: plat.X, Y: plat.Y, W: plat.W, H: plat.H}
		if r.Intersects(pr) {
			return true, pr, nil
		}
	}

	return false, Rect{}, nil
}

// CollidesOneWay checks landing on top of one-way floating platforms when descending.
func (w *World) CollidesOneWay(r Rect, prevBottom float64) (bool, float64) {
	for _, plat := range w.Platforms {
		if !plat.OneWay {
			continue
		}
		if r.X+r.W > plat.X+2 && r.X < plat.X+plat.W-2 {
			if prevBottom <= plat.Y+3 && r.Y+r.H >= plat.Y {
				return true, plat.Y
			}
		}
	}
	return false, 0
}

// HitBlockFromBelow resolves hitting a question block or brick block from underneath.
func (w *World) HitBlockFromBelow(t *Tile) {
	if t.Kind != "block" || t.Broken {
		return
	}

	// Flip any Goomba standing directly on top of the bumped block!
	aboveRect := Rect{
		X: ColToX(float64(t.Col)) - 2,
		Y: RowToY(float64(t.Row)) - 18,
		W: TileSize + 4,
		H: 18,
	}
	for _, e := range w.Enemies {
		if e.State == EnemyAlive && e.Kind == EnemyGoomba && e.Bounds().Intersects(aboveRect) {
			e.FlipDefeat(1)
			w.addScore(200, e.X, e.Y)
			if w.Audio != nil {
				w.Audio.PlaySFX("stepEnemy")
			}
		}
	}

	// Question block (variant 3).
	if t.Variant == 3 && !t.Used {
		t.Used = true
		t.Variant = 8 // used empty block sprite
		t.BumpOffset = -1
		t.BumpVel = -2.4

		bx := ColToX(float64(t.Col))
		by := RowToY(float64(t.Row))

		item := t.Item
		if item == "" {
			item = "coin"
		}
		switch item {
		case "coin":
			w.CoinPops = append(w.CoinPops, NewCoinPop(bx, by))
			w.addCoin(bx, by-14)
		case "mushroom":
			// Classic SMB rule: if Mario is already Super or Fire, spawn a Fire Flower instead!
			if w.Player.Power == PowerSmall {
				w.PowerUps = append(w.PowerUps, NewPowerUp(PowerUpMushroom, bx, by))
			} else {
				w.PowerUps = append(w.PowerUps, NewPowerUp(PowerUpFlower, bx, by))
			}
			if w.Audio != nil {
				w.Audio.PlaySFX("oneUp")
			}
		case "flower":
			w.PowerUps = append(w.PowerUps, NewPowerUp(PowerUpFlower, bx, by))
			if w.Audio != nil {
				w.Audio.PlaySFX("oneUp")
			}
		case "star":
			w.PowerUps = append(w.PowerUps, NewPowerUp(PowerUpStar, bx, by))
			if w.Audio != nil {
				w.Audio.PlaySFX("oneUp")
			}
		case "oneup":
			w.PowerUps = append(w.PowerUps, NewPowerUp(PowerUpOneUp, bx, by))
			if w.Audio != nil {
				w.Audio.PlaySFX("oneUp")
			}
		}
		return
	}

	// Normal/underground brick blocks (variant 1 or 6).
	if t.Variant == 1 || t.Variant == 6 {
		if w.Player.Power != PowerSmall {
			t.Broken = true
			bx := ColToX(float64(t.Col))
			by := RowToY(float64(t.Row))
			w.Debris = append(w.Debris, SpawnBrickDebris(bx, by, t.Variant == 6)...)
			w.addScore(50, bx, by)
			if w.Audio != nil {
				w.Audio.PlaySFX("stepEnemy")
			}
		} else {
			t.BumpOffset = -1
			t.BumpVel = -2.0
		}
	}
}

func (w *World) ActiveFireballCount() int {
	n := 0
	for _, f := range w.Fireballs {
		if f.Alive {
			n++
		}
	}
	return n
}

func (w *World) Update(in InputState) {
	w.Tick++

	// Update block bump animations.
	for _, t := range w.Tiles {
		if t.BumpOffset < 0 || t.BumpVel != 0 {
			t.BumpOffset += t.BumpVel
			t.BumpVel += 0.45
			if t.BumpOffset >= 0 {
				t.BumpOffset = 0
				t.BumpVel = 0
			}
		}
	}

	// Update VFX even during death animation.
	w.updateVFX()

	if w.Player.Dead {
		if w.Player.UpdateDeath() {
			if w.OnPlayerDied != nil {
				w.OnPlayerDied()
			}
		}
		return
	}

	// Countdown timer.
	w.TimeLeft -= 1.0 / float64(TPS)
	if w.TimeLeft <= 0 {
		w.TimeLeft = 0
		w.killPlayer()
		return
	}

	// Update Mario.
	w.Player.Update(w, in)

	// Pit fall death.
	if w.Player.Y > float64(ScreenHeight)+16 {
		w.killPlayer()
		return
	}

	// Check warp pipe entry when pressing Down while standing on a warp pipe.
	if in.Down && w.Player.OnGround {
		if wp, ok := w.checkPipeWarp(); ok {
			if w.OnWarp != nil {
				w.OnWarp(wp)
			}
			return
		}
	}

	// Collect world coins.
	pBounds := w.Player.Bounds()
	for _, c := range w.Coins {
		if !c.Collected && pBounds.Intersects(c.Bounds()) {
			c.Collected = true
			w.addCoin(c.X, c.Y)
		}
	}

	// Update & collect power-ups.
	for _, pu := range w.PowerUps {
		if pu.Collected {
			continue
		}
		pu.Update(w)
		if !pu.Emerging && !pu.Collected && pBounds.Intersects(pu.Bounds()) {
			pu.Collected = true
			w.collectPowerUp(pu)
		}
	}

	// Update fireballs & hit enemies.
	for _, fb := range w.Fireballs {
		if !fb.Alive {
			continue
		}
		fb.Update(w)
		if !fb.Alive {
			continue
		}
		fbBounds := fb.Bounds()
		for _, e := range w.Enemies {
			if e.State == EnemyAlive && fbBounds.Intersects(e.Bounds()) {
				fb.Alive = false
				dir := 1.0
				if fb.VX < 0 {
					dir = -1.0
				}
				e.FlipDefeat(dir)
				w.addScore(200, e.X, e.Y)
				if w.Audio != nil {
					w.Audio.PlaySFX("stepEnemy")
				}
				break
			}
		}
	}

	// Update enemies & resolve enemy-enemy bump and Mario collision.
	for i, e := range w.Enemies {
		e.Update(w)
		if e.State != EnemyAlive {
			continue
		}
		// Goomba-to-Goomba gentle turnaround.
		if e.Kind == EnemyGoomba && e.Activated {
			eb := e.Bounds()
			for j := i + 1; j < len(w.Enemies); j++ {
				o := w.Enemies[j]
				if o.State == EnemyAlive && o.Kind == EnemyGoomba && o.Activated && eb.Intersects(o.Bounds()) {
					e.VX = -e.VX
					o.VX = -o.VX
				}
			}
		}

		// Player vs Enemy collision.
		eb := e.Bounds()
		if !pBounds.Intersects(eb) {
			continue
		}
		if w.Player.StarTimer > 0 {
			dir := 1.0
			if w.Player.VX < 0 {
				dir = -1.0
			}
			e.FlipDefeat(dir)
			w.addScore(200, e.X, e.Y)
			if w.Audio != nil {
				w.Audio.PlaySFX("stepEnemy")
			}
			continue
		}

		// Stomp check: descending onto Goomba's top half (Piranha cannot be stomped!).
		if e.Kind == EnemyGoomba && w.Player.VY > 0 && (w.Player.Y+w.Player.H-w.Player.VY) <= eb.Y+10 {
			e.Stomp()
			if in.JumpHeld {
				w.Player.VY = StompHoldVel
			} else {
				w.Player.VY = StompBounceVel
			}
			w.Player.OnGround = false
			w.addScore(200, e.X, e.Y)
			if w.Audio != nil {
				w.Audio.PlaySFX("stepEnemy")
			}
			continue
		}

		// Otherwise Mario takes damage.
		w.damagePlayer()
		if w.Player.Dead {
			return
		}
	}

	// Flagpole victory trigger!
	flagX := ColToX(float64(w.Level.Flag.Col))
	if !w.FlagHit && w.Player.X+w.Player.W >= flagX+4 && w.Player.X <= flagX+16 {
		w.FlagHit = true
		// Height-based flagpole bonus (higher grab = bigger score).
		groundY := RowToY(3)
		ratio := (groundY - w.Player.Y) / 150.0
		if ratio < 0 {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}
		bonus := 400
		switch {
		case ratio > 0.85:
			bonus = 5000
		case ratio > 0.65:
			bonus = 2000
		case ratio > 0.40:
			bonus = 1000
		}
		w.addScore(bonus, flagX, w.Player.Y)
		if w.OnFlagHit != nil {
			w.OnFlagHit(bonus)
		}
		return
	}

	w.Camera.Follow(w.Player.X)
}

func (w *World) updateVFX() {
	cp := w.CoinPops[:0]
	for _, c := range w.CoinPops {
		if c.Update() {
			cp = append(cp, c)
		}
	}
	w.CoinPops = cp

	db := w.Debris[:0]
	for i := range w.Debris {
		if w.Debris[i].Update() {
			db = append(db, w.Debris[i])
		}
	}
	w.Debris = db

	fp := w.Popups[:0]
	for _, p := range w.Popups {
		if p.Update() {
			fp = append(fp, p)
		}
	}
	w.Popups = fp

	fb := w.Fireballs[:0]
	for _, f := range w.Fireballs {
		if f.Alive {
			fb = append(fb, f)
		}
	}
	w.Fireballs = fb
}

func (w *World) checkPipeWarp() (level.WarpDef, bool) {
	pCenter := w.Player.X + w.Player.W/2
	pBottom := w.Player.Y + w.Player.H
	for _, wp := range w.Warps {
		pipeX := ColToX(float64(wp.PipeCol))
		pipeTopY := RowToY(float64(wp.PipeTopRow))
		if pCenter >= pipeX+3 && pCenter <= pipeX+TileSize*2-3 && math.Abs(pBottom-pipeTopY) <= 3 {
			return wp, true
		}
	}
	return level.WarpDef{}, false
}

func (w *World) collectPowerUp(pu *PowerUp) {
	switch pu.Kind {
	case PowerUpMushroom:
		if w.Player.Power == PowerSmall {
			w.Player.SetPower(PowerSuper)
		}
		w.addScore(1000, pu.X, pu.Y)
		if w.Audio != nil {
			w.Audio.PlaySFX("oneUp")
		}
	case PowerUpFlower:
		w.Player.SetPower(PowerFire)
		w.addScore(1000, pu.X, pu.Y)
		if w.Audio != nil {
			w.Audio.PlaySFX("oneUp")
		}
	case PowerUpStar:
		w.Player.StarTimer = StarFrames
		w.addScore(1000, pu.X, pu.Y)
		if w.Audio != nil {
			w.Audio.PlayBGM("bgm2")
		}
	case PowerUpOneUp:
		w.Popups = append(w.Popups, &FloatingScore{X: pu.X, Y: pu.Y - 6, OneUp: true, Timer: 50})
		if w.OnExtraLife != nil {
			w.OnExtraLife()
		}
		if w.Audio != nil {
			w.Audio.PlaySFX("oneUp")
		}
	}
}

func (w *World) damagePlayer() {
	if w.Player.InvulnTimer > 0 || w.Player.StarTimer > 0 || w.Player.Dead {
		return
	}
	if w.Player.Power != PowerSmall {
		w.Player.SetPower(PowerSmall)
		w.Player.InvulnTimer = HurtInvulnFrames
		if w.Audio != nil {
			w.Audio.PlaySFX("enterTube")
		}
		return
	}
	w.killPlayer()
}

func (w *World) killPlayer() {
	if w.Player.Dead {
		return
	}
	w.Player.TriggerDeath()
	if w.Audio != nil {
		w.Audio.StopBGM()
		w.Audio.PlaySFX("die")
	}
}

func (w *World) addScore(pts int, x, y float64) {
	if w.OnAddScore != nil {
		w.OnAddScore(pts)
	}
	w.Popups = append(w.Popups, &FloatingScore{X: x, Y: y - 4, Value: pts, Timer: 42})
}

func (w *World) addCoin(x, y float64) {
	if w.OnAddCoin != nil {
		w.OnAddCoin()
	}
	w.Popups = append(w.Popups, &FloatingScore{X: x, Y: y - 4, Value: 200, Timer: 36})
}

// Draw renders the entire visible viewport of the stage with camera culling.
func (w *World) Draw(screen *ebiten.Image, assets *asset.Manager) {
	camX := math.Round(w.Camera.X)

	// Background fill (black in underground/secret room, sky otherwise).
	screen.Fill(color.RGBA{R: 0, G: 0, B: 0, A: 255})
	if bg := assets.Get(w.Level.Background); bg != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-camX, 0)
		screen.DrawImage(bg, op)
	}

	// Decorative background wallpapers (Stage 3 tree trunks).
	for _, wp := range w.Level.Wallpapers {
		sx := ColToX(float64(wp.Col)) - camX
		if sx < -TileSize || sx > ScreenWidth {
			continue
		}
		if img := assets.Get(fmt.Sprintf("wallPaper%d", wp.Variant)); img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(sx, RowToY(float64(wp.Row)))
			screen.DrawImage(img, op)
		}
	}

	// Castles.
	for _, c := range w.Level.Castles {
		sx := ColToX(float64(c.Col)) - camX
		if sx < -160 || sx > ScreenWidth+16 {
			continue
		}
		if img := assets.Get(fmt.Sprintf("castle%d", c.Variant)); img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(sx, RowToY(float64(c.Row)))
			screen.DrawImage(img, op)
		}
	}

	// Flagpole & flag.
	flagPoleX := ColToX(float64(w.Level.Flag.Col)) - camX
	if flagPoleX > -32 && flagPoleX < ScreenWidth+32 {
		if pole := assets.Get("flagPole1"); pole != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(flagPoleX, RowToY(w.Level.Flag.PoleTopRow))
			screen.DrawImage(pole, op)
		}
		if flag := assets.Get("flag1"); flag != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(flagPoleX-8, w.FlagY)
			screen.DrawImage(flag, op)
		}
	}

	// Piranha plants draw behind pipe rims so they cleanly emerge from inside!
	for _, e := range w.Enemies {
		if e.Kind == EnemyPiranha {
			e.Draw(screen, assets, camX)
		}
	}

	// Power-ups emerging from blocks draw behind tiles while emerging.
	for _, pu := range w.PowerUps {
		if pu.Emerging {
			pu.Draw(screen, assets, camX, w.Tick)
		}
	}

	// Tiles (floors, bricks, question blocks, stairs, treetop caps).
	for _, t := range w.Tiles {
		if t.Broken {
			continue
		}
		sx := ColToX(float64(t.Col)) - camX
		if sx < -TileSize || sx > ScreenWidth {
			continue
		}
		if img := assets.Get(t.SpriteKey()); img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(sx, RowToY(float64(t.Row))+t.BumpOffset)
			// Subtle shimmer on active question blocks.
			if t.Kind == "block" && t.Variant == 3 && !t.Used && (w.Tick/18)%2 == 1 {
				op.ColorScale.Scale(1.12, 1.08, 0.92, 1)
			}
			screen.DrawImage(img, op)
		}
	}

	// Floating platforms.
	for _, plat := range w.Platforms {
		sx := plat.X - camX
		if sx < -plat.W || sx > ScreenWidth {
			continue
		}
		if img := assets.Get(fmt.Sprintf("platform%d", plat.Variant)); img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(sx, plat.Y)
			screen.DrawImage(img, op)
		}
	}

	// Pipes (head + body segments).
	pipeHead := assets.Get("pipeHead1")
	pipeBody := assets.Get("pipeBody1")
	for _, p := range w.Pipes {
		sx := ColToX(float64(p.Col)) - camX
		if sx < -32 || sx > ScreenWidth {
			continue
		}
		if p.UpsideDown {
			for i := 0; i < p.Height-1; i++ {
				if pipeBody != nil {
					op := &ebiten.DrawImageOptions{}
					op.GeoM.Translate(sx, RowToY(float64(p.TopRow-i)))
					screen.DrawImage(pipeBody, op)
				}
			}
			if pipeHead != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(sx, RowToY(float64(p.TopRow-p.Height+1)))
				screen.DrawImage(pipeHead, op)
			}
		} else {
			if pipeHead != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(sx, RowToY(float64(p.TopRow)))
				screen.DrawImage(pipeHead, op)
			}
			for i := 1; i < p.Height; i++ {
				if pipeBody != nil {
					op := &ebiten.DrawImageOptions{}
					op.GeoM.Translate(sx, RowToY(float64(p.TopRow-i)))
					screen.DrawImage(pipeBody, op)
				}
			}
		}
	}

	// World coins (with gentle vertical bob).
	coinImg := assets.Get("coin1")
	if coinImg != nil {
		bob := math.Sin(float64(w.Tick)*0.12) * 1.5
		for _, c := range w.Coins {
			if c.Collected {
				continue
			}
			sx := c.X - camX
			if sx < -TileSize || sx > ScreenWidth {
				continue
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(sx, c.Y+bob)
			screen.DrawImage(coinImg, op)
		}
	}

	// Active (emerged) power-ups.
	for _, pu := range w.PowerUps {
		if !pu.Emerging {
			pu.Draw(screen, assets, camX, w.Tick)
		}
	}

	// Goombas.
	for _, e := range w.Enemies {
		if e.Kind != EnemyPiranha {
			e.Draw(screen, assets, camX)
		}
	}

	// Fireballs, coin pops, brick debris.
	for _, fb := range w.Fireballs {
		fb.Draw(screen, camX, w.Tick)
	}
	for _, c := range w.CoinPops {
		c.Draw(screen, assets, camX)
	}
	for i := range w.Debris {
		w.Debris[i].Draw(screen, camX)
	}

	// Mario.
	w.Player.Draw(screen, assets, camX)

	// Floating score popups.
	for _, pop := range w.Popups {
		if pop.OneUp {
			if img := assets.Get("oneUp"); img != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(0.65, 0.65)
				op.GeoM.Translate(pop.X-camX, pop.Y)
				screen.DrawImage(img, op)
			}
		} else {
			drawNumber(screen, assets, pop.Value, 0, pop.X-camX, pop.Y, 7)
		}
	}
}

// UsedBlockIDs returns coordinates of all hit question blocks for JSON save snapshots.
func (w *World) UsedBlockIDs() []string {
	var ids []string
	for _, t := range w.Tiles {
		if t.Used {
			ids = append(ids, t.ID())
		}
	}
	return ids
}

// BrokenBlockIDs returns coordinates of all smashed bricks for JSON save snapshots.
func (w *World) BrokenBlockIDs() []string {
	var ids []string
	for _, t := range w.Tiles {
		if t.Broken {
			ids = append(ids, t.ID())
		}
	}
	return ids
}

// TakenCoinIDs returns coordinates of all collected world coins for JSON save snapshots.
func (w *World) TakenCoinIDs() []string {
	var ids []string
	for _, c := range w.Coins {
		if c.Collected {
			ids = append(ids, c.ID())
		}
	}
	return ids
}

// ApplySavedState restores used/broken blocks and collected coins from a save snapshot.
func (w *World) ApplySavedState(used, broken, takenCoins []string) {
	usedSet := make(map[string]bool, len(used))
	for _, id := range used {
		usedSet[id] = true
	}
	brokenSet := make(map[string]bool, len(broken))
	for _, id := range broken {
		brokenSet[id] = true
	}
	coinSet := make(map[string]bool, len(takenCoins))
	for _, id := range takenCoins {
		coinSet[id] = true
	}
	for _, t := range w.Tiles {
		if usedSet[t.ID()] {
			t.Used = true
			t.Variant = 8
		}
		if brokenSet[t.ID()] {
			t.Broken = true
		}
	}
	for _, c := range w.Coins {
		if coinSet[c.ID()] {
			c.Collected = true
		}
	}
}

// drawPanel draws a semi-transparent retro dark box with a crisp white border.
func drawPanel(screen *ebiten.Image, x, y, w, h float32) {
	vector.FillRect(screen, x, y, w, h, color.RGBA{R: 12, G: 14, B: 22, A: 220}, false)
	vector.StrokeRect(screen, x, y, w, h, 1.5, color.RGBA{R: 245, G: 245, B: 245, A: 240}, false)
}
