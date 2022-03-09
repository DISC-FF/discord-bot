package database

import "gorm.io/gorm"

// ContentCreator represents a YouTuber channel and discord user
type ContentCreator struct {
	gorm.Model

	// UserID is the discord user snowflake id
	UserID uint64 `gorm:"uniqueIndex"`

	// YTChannelID is the YouTube channel id
	YTChannelID string `gorm:"uniqueIndex;size:24"`
	// YTPlaylistID is the channel uploads playlist id
	YTPlaylistID string `gorm:"unique;size:24"`
}
