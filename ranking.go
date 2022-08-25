package discffbot

import (
	"errors"
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/utils"
	"github.com/bwmarrin/discordgo"
	"github.com/jellydator/ttlcache/v3"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"gorm.io/gorm"
	"math/rand"
	"strconv"
	"time"
)

var usersCache = ttlcache.New[uint64, time.Time](
	ttlcache.WithTTL[uint64, time.Time](3 * time.Minute),
)

func init() {
	go usersCache.Start()

	commands = append(commands, &command{
		command: &discordgo.ApplicationCommand{
			Name:        "rank",
			Type:        discordgo.ChatApplicationCommand,
			Description: "View yours or someone else's rank",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "user",
					Description: "user to view",
					Type:        discordgo.ApplicationCommandOptionUser,
					Required:    false,
				},
			},
		},
		handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			user := getUserFromInteraction(i.Interaction)

			targetUser := user
			if len(i.ApplicationCommandData().Options) > 0 {
				userID := i.ApplicationCommandData().Options[0].Value.(string)

				var err error
				if targetUser, err = s.User(userID); err != nil {
					config.Logger.Errorw("failed to fetch discord user",
						"error", err,
					)
					return
				}
			}

			var discordUser struct {
				Experience uint64
				GlobalRank *uint64
			}
			if result := database.DB.Model(&database.DiscordUser{}).Select(
				"experience", "(SELECT COUNT(*) FROM discord_users AS DU WHERE discord_users.experience < DU.experience) AS GlobalRank",
			).First(&discordUser, "user_id = ?", targetUser.ID); result.Error != nil {
				if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
					config.Logger.Errorw("failed to get or create discord user",
						"error", result.Error,
					)
					return
				}

				discordUser.GlobalRank = nil
			}

			level := getLevelForXP(discordUser.Experience)
			currentLvlXP := getXPForLevel(level)

			currentXP := discordUser.Experience - currentLvlXP
			totalXP := getXPForLevel(level+1) - currentLvlXP
			neededXP := totalXP - currentXP

			p := message.NewPrinter(language.English)
			bar := utils.NewProgressBar(currentXP, totalXP, p)

			var globalRank string
			if discordUser.GlobalRank != nil {
				globalRank = fmt.Sprintf("Global Rank #%d", *discordUser.GlobalRank+1)
			}

			var rankCard = &discordgo.MessageEmbed{
				Color:       0xc33131,
				Description: p.Sprintf("Currently at level **%d** and needs **%d** experience to level up.```yaml\n%s```", level, neededXP, bar),
				Author: &discordgo.MessageEmbedAuthor{
					Name:    fmt.Sprintf("%s#%s", targetUser.Username, targetUser.Discriminator),
					IconURL: targetUser.AvatarURL("100"),
				},
				Footer: &discordgo.MessageEmbedFooter{
					Text: globalRank,
				},
				Timestamp: time.Now().Format(time.RFC3339),
			}

			var flags discordgo.MessageFlags
			if i.ChannelID != "488835227406565406" {
				flags = discordgo.MessageFlagsEphemeral
			}

			if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Embeds: []*discordgo.MessageEmbed{rankCard},
					Flags:  flags,
				},
			}); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		},
	})

	handlers = append(handlers, handler{f: func(s *discordgo.Session, msg *discordgo.MessageCreate) {
		if msg.Author == nil || msg.Author.Bot || msg.Author.ID == s.State.User.ID {
			return
		}
		if msg.GuildID != config.Config.Ranking.GuildID {
			return
		}
		if !contains(config.Config.Ranking.Channels, msg.ChannelID) {
			return
		}

		if msg.Author.ID == "154640091044773888" {
			if sqlDB, err := database.DB.DB(); err == nil {
				config.Logger.Infow("database stats", "db", sqlDB.Stats())
			}
		}

		iUserID, _ := strconv.ParseUint(msg.Author.ID, 10, 64)
		if cachedTime := usersCache.Get(iUserID); cachedTime != nil {
			if cachedTime.Value().After(time.Now()) {
				return
			}
		}

		// 1 minute delay
		usersCache.Set(iUserID, time.Now().Add(1*time.Minute), ttlcache.DefaultTTL)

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
	}})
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
