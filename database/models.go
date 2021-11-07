package database

import "gorm.io/gorm"

// ContentCreator represents a YouTuber channel and discord user
type ContentCreator struct {
	gorm.Model

	// UserID is the discord user snowflake id
	UserID uint64 `gorm:"uniqueIndex"`

	// ChannelID is the YouTube channel id
	ChannelID string `gorm:"uniqueIndex;size:24"`
	// PlaylistID is the channel uploads playlist id
	PlaylistID string `gorm:"unique;size:24"`
}
