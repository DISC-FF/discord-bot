package services

import (
	"errors"
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/DISC-FF/discord-bot/utils"
	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
	"math/rand"
	"strconv"
	"time"
)

func init() {
	discord.AddEventHandler(func(s *discordgo.Session, msg *discordgo.MessageCreate) {
		if msg.Author == nil || msg.Author.Bot || msg.Author.ID == s.State.User.ID {
			return
		}
		if msg.GuildID != config.Config.Ranking.GuildID {
			return
		}
		if !utils.Contains(config.Config.Ranking.Channels, msg.ChannelID) {
			return
		}

		limiterKey := fmt.Sprintf("ranking/%s", msg.Author.ID)
		globalRateLimiter.HasOrCreateKey(limiterKey, 1, 1*time.Minute)
		if ok, _ := globalRateLimiter.ShouldAllow(limiterKey, 1); !ok {
			return
		}

		iUserID, _ := strconv.ParseUint(msg.Author.ID, 10, 64)
		discordUser, err := getOrCreateDiscordUser(iUserID)
		if err != nil {
			config.Logger.Errorw("failed to get or create discord user",
				"error", err,
			)
			return
		}

		lastXP := discordUser.Experience
		randomXP := getRandomExperience()

		if result := database.DB.Model(discordUser).Update("experience", gorm.Expr("experience + ?", randomXP)); result.Error != nil {
			config.Logger.Errorw("failed to update discord user",
				"error", result.Error,
			)
			return
		}

		// MariaDB doesn't support UPDATE...RETURNING
		if result := database.DB.Select("experience").Find(discordUser); result.Error != nil {
			config.Logger.Errorw("failed to query discord user",
				"error", result.Error,
			)
			return
		}

		lastLvl := getLevelForXP(lastXP)
		newLvl := getLevelForXP(discordUser.Experience)

		if lastLvl != newLvl {
			if role, ok := config.Config.Ranking.Levels[newLvl]; ok {
				if err := s.GuildMemberRoleAdd(config.Config.Ranking.GuildID, msg.Author.ID, role); err != nil {
					config.Logger.Errorw("failed to add guild member role",
						"error", err,
					)
				}
			}
		}
	})
}

// x = level   y = total xp
// y = (5x(x+7)(2x+13))/6
func getXPForLevel(level int) uint64 {
	return uint64((5 * level * (level + 7) * (2*level + 13)) / 6)
}

func getLevelForXP(xp uint64) int {
	for level := 0; ; level++ {
		if getXPForLevel(level) > xp {
			return level - 1
		}
	}
}

func getRandomExperience() int {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(25-15+1) + 15
}

func getOrCreateDiscordUser(userID uint64) (*database.DiscordUser, error) {
	var discordUser = &database.DiscordUser{}
	if result := database.DB.First(discordUser, "user_id = ?", userID); result.Error != nil {
		if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, result.Error
		}

		discordUser.UserID = userID
		if result := database.DB.Create(discordUser); result.Error != nil {
			return nil, result.Error
		}
	}
	return discordUser, nil
}
