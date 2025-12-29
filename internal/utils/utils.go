package utils

import (
	nanoid "github.com/matoous/go-nanoid/v2"
)

func GenerateID() (string, error) {
	// Generate a 8-character consistent ID
	return nanoid.New(8)
}
