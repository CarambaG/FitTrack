package model

type Recommendation struct {
	ID      int64  `json:"id"`
	UserID  int64  `json:"user_id"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

type GenerateRequest struct {
	Goal        string  `json:"goal"`
	TotalVolume float64 `json:"total_volume"`
}
