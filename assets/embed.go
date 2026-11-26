package assets

import "embed"

// FS embeds all game sprites, OGG audio clips, and JSON level definitions.
//
//go:embed images/*.png sounds/*.ogg levels/*.json
var FS embed.FS
