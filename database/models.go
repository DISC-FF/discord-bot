package database

import (
	"gorm.io/datatypes"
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

		CreatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP"`
		UpdatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP"`
		DeletedAt gorm.DeletedAt `gorm:"index"`
	}

	LogType        uint8
	DiscordUserLog struct {
		ID uint64 `gorm:"primarykey"`

		UserID uint64  `gorm:"not null"`
		Type   LogType `gorm:"not null"`

		Data datatypes.JSON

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

	SuggestionStatus int
	Suggestion       struct {
		ID uint64 `gorm:"primarykey"`

		Title       string           `gorm:"size:96;not null"`
		Description string           `gorm:"size:512;not null"`
		Status      SuggestionStatus `gorm:"type:TINYINT UNSIGNED NOT NULL;default:0"`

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
	LogSteamLinked LogType = iota
	LogSteamUnlinked
)

const (
	StatusUnderReview SuggestionStatus = iota
	StatusNeedsInformation
	StatusConsidering
	StatusAccepted
	StatusDenied
)

var (
	AllLogTypes = []LogType{
		LogSteamLinked, LogSteamUnlinked,
	}

	AllSuggestionStatus = []SuggestionStatus{
		StatusUnderReview, StatusNeedsInformation,
		StatusConsidering, StatusAccepted, StatusDenied,
	}
)

func (status SuggestionStatus) Reaction() (string, uint64) {
	switch status {
	case StatusUnderReview:
		return "UnderReview", 740767925975122011
	case StatusNeedsInformation:
		return "NeedInfo", 740767866969915482
	case StatusConsidering:
		return "Consider", 740767838729404541
	case StatusAccepted:
		return "Accepted", 979091784107974686
	case StatusDenied:
		return "Nope", 740767892932526100
	default:
		return "", 0
	}
}

func (status SuggestionStatus) String() string {
	switch status {
	case StatusUnderReview:
		return "Under Review"
	case StatusNeedsInformation:
		return "Needs Information"
	case StatusConsidering:
		return "Considering"
	case StatusAccepted:
		return "Accepted"
	case StatusDenied:
		return "Denied"
	default:
		return ""
	}
}
