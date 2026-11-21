// Package characters owns the reviewed character-image catalog used by learner profiles.
package characters

import "time"

const (
	MaxImageBytes     = 256 * 1024
	MaxImageDimension = 512
)

type Status string

const (
	StatusActive  Status = "active"
	StatusRetired Status = "retired"
)

type Asset struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Version     int       `json:"version"`
	DisplayName string    `json:"displayName"`
	MIMEType    string    `json:"-"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	ByteLength  int       `json:"-"`
	SHA256      []byte    `json:"-"`
	ImageData   []byte    `json:"-"`
	AltText     string    `json:"altText"`
	Provenance  string    `json:"-"`
	Status      Status    `json:"-"`
	CreatedAt   time.Time `json:"-"`
}

type CatalogItem struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Version     int    `json:"version"`
	DisplayName string `json:"displayName"`
	AltText     string `json:"altText"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	ImageURL    string `json:"imageUrl"`
	ETag        string `json:"etag"`
}

func (a Asset) CatalogItem() CatalogItem {
	return CatalogItem{
		ID: a.ID, Key: a.Key, Version: a.Version, DisplayName: a.DisplayName, AltText: a.AltText,
		Width: a.Width, Height: a.Height, ImageURL: "/api/v1/character-assets/" + a.ID + "/image", ETag: ETag(a.SHA256),
	}
}
