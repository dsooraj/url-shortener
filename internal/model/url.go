package model

import "time"

type ShortURL struct {
	ID        string    `json:"id" bson:"_id"`
	Original  string    `json:"original_url" bson:"original_url"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}
