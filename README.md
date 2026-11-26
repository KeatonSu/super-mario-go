# Super Mario Bros. — Go + Ebitengine Enhanced Edition

A modern, ground-up rebuild and enhancement of [SuperMario_refresh](https://github.com/KeatonSu/SuperMario_refresh) (originally written in Java Swing), powered by **Go** and **Ebitengine v2**.

**Play Online (WebAssembly / GitHub Pages):** https://keatonsu.github.io/super-mario-go/

## What's New vs. the Legacy Java Version

| Area | Legacy Java Swing | `super-mario-go` (Go + Ebitengine) |
|---|---|---|
| **Architecture** | Static globals across `SuperMario`, `Stage`, `Map` | Clean scene state machine (`Title → Intro → Playing → Warp → Clear → End`), zero global state |
| **Levels** | 923 lines hardcoded in `Map.java` | Data-driven JSON stages (`assets/levels/stage1-3.json`) with O(1) spatial grid collision |
| **Rendering & Assets** | Per-frame `ImageIO.read` from disk, fixed 400×318 | Startup GPU texture cache via `go:embed`, crisp 3× integer scaling (`1200×840`, resizable) |
| **Audio** | Single static `Clip` (28 MB WAVs, BGM leak) | Multi-channel OGG Vorbis (2.2 MB total): looping BGM + concurrent SFX + mute toggle |
| **Physics & Feel** | 30 FPS fixed step, overlap glitches | 60 TPS X/Y-separated collision, variable jump height, coyote time, jump buffering, corner nudge |
| **Save / Load** | Java `Serializable` on `JPanel` | Clean JSON snapshots (`mario_save.json` on desktop, `localStorage` in WebAssembly) |
| **Distribution** | Manual `javac` + `out/` committed in Git | Single self-contained binary + **WebAssembly** browser build + GitHub Actions CI |

## Enhanced Gameplay Features

All 3 classic stages (including Stage 1 & Stage 2 hidden coin rooms) are faithfully preserved, plus previously unused sprites and audio have been brought to life:

- **Super Mushroom**: Grow into Super Mario (24px tall, absorb one hit, smash bricks into flying debris!)
- **Fire Flower**: Transform into Fire Mario and launch bouncing fireballs (`X` / `Shift` / `J`)
- **Invincibility Star**: Rainbow invincibility with fast `bgm2` theme that knocks out enemies on contact
- **1-Up Mushroom**: Extra lives from special question blocks (and every 100 coins)
- **Pipe Piranha Plants (`pakku`)**: Emerge and chomp on pipes, respecting classic Mario proximity rules
- **Enhanced Goombas (`kuribou`)**: Camera-activated patrol, wall/peer turning, squashed death animation, and block-bump flip defeats
- **Full Flagpole & Castle Sequence**: Height-based flagpole bonus, castle walk-in, and remaining-time score tally

## Controls

| Action | Keys |
|---|---|
| Move Left / Right | `←` / `→` or `A` / `D` |
| Jump (hold for higher jump) | `Space`, `↑`, `W`, or `Z` |
| Run / Shoot Fireball | `Shift`, `X`, or `J` |
| Enter Warp Pipe | `↓` or `S` (while standing on a warp pipe) |
| Pause / Resume | `P` or `Esc` |
| Save / Load Progress | `F5` / `K` (Save), `F9` / `L` (Load) |
| Mute / Unmute Audio | `M` |
| Quick Restart Stage | `R` |

## Quick Start

### Desktop (macOS / Linux / Windows)
```bash
go run ./cmd/supermario
```

Build a standalone binary (all sprites, OGG audio, and JSON levels are embedded):
```bash
make build
./dist/supermario
```

### Run Tests
```bash
make test
```

### Build for WebAssembly (Play in Browser)
```bash
make wasm
python3 -m http.server -d dist/web 8080
# Open http://localhost:8080
```

## Project Structure

```text
├── cmd/supermario/main.go      # Entry point
├── assets/                     # Embedded PNG sprites, OGG audio, and JSON stages
│   ├── embed.go
│   ├── images/
│   ├── sounds/
│   └── levels/stage{1,2,3}.json
├── internal/
│   ├── asset/manager.go        # Preloaded GPU sprite cache
│   ├── audio/manager.go        # Looping BGM + concurrent SFX mixer
│   ├── level/                  # JSON level schema & loader
│   ├── save/                   # Desktop JSON & WASM localStorage persistence
│   └── game/                   # 60 TPS physics, player, enemies, items, world, HUD, scenes
└── web/index.html              # WebAssembly host page
```

## License

For educational and personal portfolio purposes.
