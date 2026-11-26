package game

import (
	"fmt"
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/KeatonSu/super-mario-go/internal/asset"
)

// drawNumber renders an integer using the original 8x8 pixel digit sprites (0.png - 9.png).
func drawNumber(screen *ebiten.Image, assets *asset.Manager, value, minDigits int, x, y, size float64) {
	if value < 0 {
		value = 0
	}
	s := strconv.Itoa(value)
	for len(s) < minDigits {
		s = "0" + s
	}
	scale := size / 8.0
	for i := 0; i < len(s); i++ {
		d := int(s[i] - '0')
		img := assets.Digit(d)
		if img == nil {
			continue
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(x+float64(i)*size, y)
		screen.DrawImage(img, op)
	}
}

// DrawHUD renders the classic top status bar (Score, Coins, World, Time) plus power-up & mute badges.
func DrawHUD(screen *ebiten.Image, assets *asset.Manager, score, coins, stageNum, timeLeft int, power PowerState, starTimer int, muted bool, showTime bool) {
	if ui := assets.Get("UI"); ui != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(0, -20)
		screen.DrawImage(ui, op)
	}

	const digitSize = 11.0
	// Score (6 digits)
	drawNumber(screen, assets, score, 6, 12, 27, digitSize)
	// Coins (2 digits)
	drawNumber(screen, assets, coins, 2, 168, 27, digitSize)
	// World 1-X
	drawNumber(screen, assets, 1, 1, 228, 27, digitSize)
	drawNumber(screen, assets, stageNum, 1, 266, 27, digitSize)
	// Countdown Time
	if showTime {
		drawNumber(screen, assets, timeLeft, 3, 322, 27, digitSize)
	}

	// Compact power-up status badge in bottom-left corner during gameplay.
	if showTime {
		var iconKey string
		switch {
		case starTimer > 0:
			iconKey = "star"
		case power == PowerFire:
			iconKey = "fireFlower"
		case power == PowerSuper:
			iconKey = "mushroom"
		}
		if iconKey != "" {
			if icon := assets.Get(iconKey); icon != nil {
				vector.FillRect(screen, 6, ScreenHeight-22, 18, 18, color.RGBA{R: 0, G: 0, B: 0, A: 140}, false)
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(0.85, 0.85)
				op.GeoM.Translate(8, ScreenHeight-20)
				screen.DrawImage(icon, op)
			}
		}
		if muted {
			ebitenutil.DebugPrintAt(screen, "MUTED", ScreenWidth-44, ScreenHeight-16)
		}
	}
}

// DrawToast renders transient feedback banners (e.g., "GAME SAVED", "MUTED").
func DrawToast(screen *ebiten.Image, msg string, timer int) {
	if msg == "" || timer <= 0 {
		return
	}
	w := float32(len(msg)*6 + 18)
	x := (float32(ScreenWidth) - w) / 2
	drawPanel(screen, x, 48, w, 20)
	ebitenutil.DebugPrintAt(screen, msg, int(x)+9, 51)
}

// DrawTitleScreen renders a vibrant retro title screen over Stage 1's backdrop.
func DrawTitleScreen(screen *ebiten.Image, assets *asset.Manager, highScore, tick int) {
	if bg := assets.Get("bg1"); bg != nil {
		op := &ebiten.DrawImageOptions{}
		screen.DrawImage(bg, op)
	} else {
		screen.Fill(color.RGBA{R: 92, G: 148, B: 252, A: 255})
	}

	// Ground preview strip.
	if floor := assets.Get("floor1"); floor != nil {
		for col := 0; col <= ScreenWidth/TileSize; col++ {
			for row := 1; row <= 2; row++ {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(ColToX(float64(col)), RowToY(float64(row)))
				screen.DrawImage(floor, op)
			}
		}
	}

	// Title marquee box.
	drawPanel(screen, 52, 34, 296, 86)
	vector.FillRect(screen, 56, 38, 288, 78, color.RGBA{R: 184, G: 52, B: 28, A: 235}, false)
	ebitenutil.DebugPrintAt(screen, "SUPER MARIO BROS.", 142, 54)
	ebitenutil.DebugPrintAt(screen, "GO + EBITENGINE ENHANCED EDITION", 100, 74)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("HIGH SCORE: %06d", highScore), 140, 94)

	// Animated Mario & Mushroom showcase.
	if m := assets.Get("marioWalkRight2"); m != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(1.5, 1.5)
		op.GeoM.Translate(76, 224)
		screen.DrawImage(m, op)
	}
	if mush := assets.Get("mushroom"); mush != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(282, 232)
		screen.DrawImage(mush, op)
	}
	if fl := assets.Get("fireFlower"); fl != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(306, 232)
		screen.DrawImage(fl, op)
	}
	if st := assets.Get("star"); st != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(330, 232)
		screen.DrawImage(st, op)
	}

	// Blinking start prompt + controls guide.
	drawPanel(screen, 48, 134, 304, 82)
	if (tick/25)%2 == 0 {
		ebitenutil.DebugPrintAt(screen, ">>> PRESS ENTER OR SPACE TO START <<<", 86, 144)
	}
	ebitenutil.DebugPrintAt(screen, "MOVE: Arrows/WASD   JUMP: Space/Up/Z", 66, 166)
	ebitenutil.DebugPrintAt(screen, "RUN & FIRE: Shift/X  PIPE: Down/S", 66, 180)
	ebitenutil.DebugPrintAt(screen, "SAVE: F5/K  LOAD: F9/L  PAUSE: P  MUTE: M", 66, 194)
}

// DrawStageIntro renders the classic black WORLD 1-X + Mario x Lives transition screen.
func DrawStageIntro(screen *ebiten.Image, assets *asset.Manager, score, coins, stageNum, lives int) {
	screen.Fill(color.RGBA{R: 0, G: 0, B: 0, A: 255})
	if start := assets.Get("start"); start != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(0, -34)
		screen.DrawImage(start, op)
	}
	DrawHUD(screen, assets, score, coins, stageNum, 400, PowerSmall, 0, false, false)

	// Center World 1-X and remaining lives digits aligned with start.png.
	drawNumber(screen, assets, 1, 1, 206, 118, 12)
	drawNumber(screen, assets, stageNum, 1, 246, 118, 12)
	drawNumber(screen, assets, lives, 1, 218, 166, 12)

	ebitenutil.DebugPrintAt(screen, "GET READY!", 170, 214)
}

// DrawEndScreen renders either Game Over or Victory with score and restart prompt.
func DrawEndScreen(screen *ebiten.Image, assets *asset.Manager, victory bool, score, highScore, tick int) {
	screen.Fill(color.RGBA{R: 0, G: 0, B: 0, A: 255})
	if victory {
		if end := assets.Get("gameEnd"); end != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(0, -34)
			screen.DrawImage(end, op)
		}
		ebitenutil.DebugPrintAt(screen, "ALL 3 STAGES CLEARED!", 136, 62)
	} else {
		drawPanel(screen, 80, 56, 240, 54)
		ebitenutil.DebugPrintAt(screen, "G A M E   O V E R", 148, 76)
	}

	ebitenutil.DebugPrintAt(screen, "FINAL SCORE", 164, 152)
	drawNumber(screen, assets, score, 6, 158, 170, 14)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("HIGH SCORE: %06d", highScore), 142, 198)

	if (tick/25)%2 == 0 {
		ebitenutil.DebugPrintAt(screen, "PRESS ENTER OR SPACE TO PLAY AGAIN", 96, 228)
	}
}
