package model

type FileObject struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	ObjectKey   string `json:"object_key"`
	ContentType string `json:"content_type"`
	PublicURL   string `json:"public_url"`
}
