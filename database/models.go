package database

import "time"

type (
	ContentCreator struct {
		ID uint64 `gorm:"primarykey"`

		UserID uint64 `gorm:"uniqueIndex;not null"`

		YTChannelID  string `gorm:"uniqueIndex;size:24;not null"`
		YTPlaylistID string `gorm:"unique;size:24;not null"`

		CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	}

	Suggestion struct {
		ID uint64 `gorm:"primarykey"`

		Title       string `gorm:"size:48;not null"`
		Description string `gorm:"size:512;not null"`

		UserID    uint64 `gorm:"index;not null"`
		GuildID   uint64 `gorm:"index:idx_suggestions_message,unique;not null"`
		ChannelID uint64 `gorm:"index:idx_suggestions_message,unique"`
		MessageID uint64 `gorm:"index:idx_suggestions_message,unique"`

		UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
		CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	}
)
