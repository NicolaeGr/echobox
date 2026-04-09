package models

import "gorm.io/gorm"

type Artist struct {
	gorm.Model
	Name   string
	Songs  []Song
	Albums []Album
	Bio    string
	MBID   string
}

type Album struct {
	gorm.Model
	Title    string
	ArtistID uint
	Artist   Artist
	Songs    []Song
	Year     int
	CoverURL string
	MBID     string
}

type Song struct {
	gorm.Model
	Title       string
	Path        string `gorm:"uniqueIndex"`
	ArtistID    uint
	Artist      Artist
	AlbumID     *uint
	Album       *Album
	Duration    int
	TrackNumber int
	MBID        string
}
