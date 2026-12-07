package domain

type Vector3 struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	Z float32 `json:"z"`
}

type PlayerData struct {
	Type       string  `json:"type"`
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Position   Vector3 `json:"position"`
	Speed      Vector3 `json:"speed"`
	Rotation   float32 `json:"rotation"`
	MaxHP      float32 `json:"maxHP"`
	HP         float32 `json:"hp"`
	Mass       float32 `json:"mass"`
	Bounciness float32 `json:"bounciness"`
	Friction   float32 `json:"friction"`
	Size       float32 `json:"size"`
	Score      int     `json:"score"`
	GrabTarget string  `json:"grabTarget"`
	GrabLength float32 `json:"grabLength"`
	KillerID   string  `json:"killerID"`
	// 2026-12 追加: 玉の色と番号、生きているか、倒した数・落ちた数
	Color  int  `json:"color"`
	Alive  bool `json:"alive"`
	Kills  int  `json:"kills"`
	Deaths int  `json:"deaths"`
}

type ItemData struct {
	Type        string  `json:"type"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Attribute   int     `json:"attribute"`
	Rarity      int     `json:"rarity"`
	Position    Vector3 `json:"position"`
	Speed       Vector3 `json:"speed"`
	Rotation    float32 `json:"rotation"`
	Size        float32 `json:"size"`
	Mass        float32 `json:"mass"`
	LastTouched string  `json:"lastTouched"`
}

type BulletData struct {
	Type          string  `json:"type"`
	ID            string  `json:"id"`
	FirstPosition Vector3 `json:"firstPosition"`
	FirstSpeed    Vector3 `json:"firstSpeed"`
	RemainingTime float32 `json:"remainingTime"`
	Attack        float32 `json:"attack"`
	Size          float32 `json:"size"`
	ShooterID     string  `json:"shooterID"`
}

// KillData は、だれかが穴に落ちたことを知らせる。KillerPlayerID が空なら自滅
type KillData struct {
	Type           string `json:"type"`
	KilledPlayerID string `json:"killedPlayerID"`
	KillerPlayerID string `json:"killerPlayerID"`
	KilledName     string `json:"killedName"`
	KillerName     string `json:"killerName"`
}

// PocketData は、アイテムを穴に落として手に入れたことを知らせる（クライアント→サーバー）
type PocketData struct {
	Type       string `json:"type"`
	ItemID     string `json:"itemID"`
	PlayerID   string `json:"playerID"`
	PlayerName string `json:"playerName"`
}

// ItemRemoveData は、場からアイテムが消えたことを知らせる（サーバー→クライアント）
type ItemRemoveData struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	PlayerID   string `json:"playerID"`
	PlayerName string `json:"playerName"`
	ItemName   string `json:"itemName"`
}

// LeaveData は、プレイヤーが抜けたことを知らせる（サーバー→クライアント）
type LeaveData struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}
