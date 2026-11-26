package level

// Data is the JSON representation of a complete Super Mario stage.
// Coordinates use tile columns (from left, 0-indexed) and rows from bottom
// (row 1 = bottom floor tile, row 2 = top floor tile, row 3 = ground surface).
type Data struct {
	ID         int              `json:"id"`
	Name       string           `json:"name"`
	Background string           `json:"background"`
	BGM        string           `json:"bgm"`
	TimeLimit  float64          `json:"time_limit"`
	WidthCols  int              `json:"width_cols"`
	MainMaxCol int              `json:"main_max_col"`
	Spawn      SpawnPoint       `json:"spawn"`
	Flag       FlagDef          `json:"flag"`
	Castles    []CastleDef      `json:"castles"`
	Tiles      []TileDef        `json:"tiles"`
	Platforms  []PlatformDef    `json:"platforms"`
	Pipes      []PipeDef        `json:"pipes"`
	Warps      []WarpDef        `json:"warps"`
	Coins      []CoinDef        `json:"coins"`
	Wallpapers []WallpaperDef   `json:"wallpapers"`
	Enemies    []EnemySpawnDef  `json:"enemies"`
}

type SpawnPoint struct {
	Col float64 `json:"col"`
	Row float64 `json:"row"`
}

type FlagDef struct {
	Col           int     `json:"col"`
	PoleTopRow    float64 `json:"pole_top_row"`
	FlagRow       float64 `json:"flag_row"`
	CastleDoorCol int     `json:"castle_door_col"`
}

type CastleDef struct {
	Col     int `json:"col"`
	Row     int `json:"row"`
	Variant int `json:"variant"`
}

type TileDef struct {
	Col     int    `json:"col"`
	Row     int    `json:"row"`
	Kind    string `json:"kind"`    // "floor", "block", "platform"
	Variant int    `json:"variant"` // sprite number
	Item    string `json:"item,omitempty"`
}

type PlatformDef struct {
	Col     int  `json:"col"`
	Row     int  `json:"row"`
	Variant int  `json:"variant"`
	OneWay  bool `json:"one_way"`
}

type PipeDef struct {
	Col        int    `json:"col"`
	TopRow     int    `json:"top_row"`
	Height     int    `json:"height"`
	WarpID     string `json:"warp_id,omitempty"`
	HasPiranha bool   `json:"has_piranha,omitempty"`
	UpsideDown bool   `json:"upside_down,omitempty"`
}

type WarpDef struct {
	ID         string  `json:"id"`
	PipeCol    int     `json:"pipe_col"`
	PipeTopRow int     `json:"pipe_top_row"`
	DestCol    float64 `json:"dest_col"`
	DestRow    float64 `json:"dest_row"`
	LockCamera bool    `json:"lock_camera"`
	CameraXCol int     `json:"camera_x_col"`
}

type CoinDef struct {
	Col int `json:"col"`
	Row int `json:"row"`
}

type WallpaperDef struct {
	Col     int `json:"col"`
	Row     int `json:"row"`
	Variant int `json:"variant"`
}

type EnemySpawnDef struct {
	Type string  `json:"type"` // "goomba"
	Col  float64 `json:"col"`
	Row  float64 `json:"row"`
}
