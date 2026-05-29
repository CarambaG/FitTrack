package model

type Exercise struct {
	ID                int64    `json:"id"`
	Name              string   `json:"name"`
	MuscleGroup       string   `json:"muscle_group"`
	Equipment         string   `json:"equipment"`
	Difficulty        string   `json:"difficulty"`
	Technique         string   `json:"technique"`
	Contraindications []string `json:"contraindications"`
}

type Filter struct {
	MuscleGroup string
	Equipment   string
	Difficulty  string
}
