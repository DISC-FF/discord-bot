package database

import (
	"gorm.io/gorm"
	"time"
)

type (
	ContentCreator struct {
		ID uint64 `gorm:"primarykey"`

		UserID uint64 `gorm:"uniqueIndex;not null"`

		YTChannelID  string `gorm:"uniqueIndex;size:24;not null"`
		YTPlaylistID string `gorm:"unique;size:24;not null"`

		CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	}

	ServerList struct {
		ID uint64 `gorm:"primarykey"`

		GuildID   uint64 `gorm:"index:idx_serverlist_message,unique;not null"`
		ChannelID uint64 `gorm:"index:idx_serverlist_message,unique;not null"`
		MessageID uint64 `gorm:"index:idx_serverlist_message,unique;not null"`

		CreatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP"`
		DeletedAt gorm.DeletedAt `gorm:"index"`
	}

	DiscordUser struct {
		ID uint64 `gorm:"primarykey"`

		UserID  uint64  `gorm:"uniqueIndex;not null"`
		SteamID *uint64 `gorm:"uniqueIndex"`

		Experience uint64 `gorm:"not null;default:0"`

		Logs []DiscordUserLog `gorm:"foreignKey:UserID"`

		CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
		UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	}

	LogType        uint8
	DiscordUserLog struct {
		ID uint64 `gorm:"primarykey"`

		UserID uint64  `gorm:"not null"`
		Type   LogType `gorm:"not null"`

		CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	}

	LinkRequest struct {
		ID uint64 `gorm:"primarykey"`

		DiscordUserID *uint64 `gorm:"index"`
		SteamUserID   *uint64 `gorm:"index"`

		// 26 + 26 + 10 = 62 ^ 8 = 218,340,105,584,896
		Code string `gorm:"uniqueIndex;size:8;not null"`

		CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
		ExpiresAt time.Time `gorm:"not null"`
	}

	Status     int
	Suggestion struct {
		ID uint64 `gorm:"primarykey"`

		Title       string `gorm:"size:96;not null"`
		Description string `gorm:"size:512;not null"`
		Status      Status `gorm:"type:TINYINT UNSIGNED NOT NULL;default:0"`

		UserID    uint64  `gorm:"index;not null"`
		GuildID   uint64  `gorm:"index:idx_suggestions_message,unique;not null"`
		ChannelID *uint64 `gorm:"index:idx_suggestions_message,unique"`
		MessageID *uint64 `gorm:"index:idx_suggestions_message,unique"`

		CreatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP"`
		UpdatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP"`
		DeletedAt gorm.DeletedAt `gorm:"index"`
	}
)

const (
	StatusUnderReview Status = iota
	StatusNeedInfo
	StatusConsider
	StatusDone
	StatusNope
)

func (status Status) String() string {
	switch status {
	case StatusUnderReview:
		return "Under Review"
	case StatusNeedInfo:
		return "Needs Information"
	case StatusConsider:
		return "Considering"
	case StatusDone:
		return "Done"
	case StatusNope:
		return "Nope"
	default:
		return "Unknown"
	}
}
