package model

type Profile struct {
	UserID      int64    `json:"user_id"`
	Name        string   `json:"name"`
	Age         int      `json:"age"`
	HeightCM    float64  `json:"height_cm"`
	WeightKG    float64  `json:"weight_kg"`
	Goal        string   `json:"goal"`
	Level       string   `json:"level"`
	Equipment   []string `json:"equipment"`
	Limitations []string `json:"limitations"`
}
