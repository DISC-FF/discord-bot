package services

import (
	"errors"
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/DISC-FF/discord-bot/utils"
	"github.com/bwmarrin/discordgo"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"gorm.io/gorm"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func init() {
	discord.RegisterCommand(&discord.Command{
		Command: &discordgo.ApplicationCommand{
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
		Handler: func(session *discordgo.Session, i *discordgo.InteractionCreate) {
			user := utils.GetUserFromInteraction(i.Interaction)

			targetUser := user
			if len(i.ApplicationCommandData().Options) > 0 {
				userID := i.ApplicationCommandData().Options[0].Value.(string)
				uUserID, _ := strconv.ParseUint(userID, 10, 64)

				var err error
				if targetUser, err = discord.GetUser(uUserID); err != nil {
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
				"experience, (SELECT COUNT(*) FROM discord_users AS DU WHERE discord_users.experience < DU.experience AND DU.deleted_at IS NULL) AS GlobalRank",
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
				Color: 0xaae4f9,
				Author: &discordgo.MessageEmbedAuthor{
					Name:    fmt.Sprintf("%s#%s", targetUser.Username, targetUser.Discriminator),
					IconURL: targetUser.AvatarURL("100"),
				},
				Description: p.Sprintf("Currently at level **%d** and needs **%d** experience to level up.```yaml\n%s```", level, neededXP, bar),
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

	var minPage float64 = 1
	discord.RegisterCommand(&discord.Command{
		Command: &discordgo.ApplicationCommand{
			Name:        "leaderboard",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Show the ranking leaderboard",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "page",
					Description: "Leaderboard page",
					Type:        discordgo.ApplicationCommandOptionInteger,
					Required:    false,
					MinValue:    &minPage,
				},
			},
		},
		Handler: func(session *discordgo.Session, i *discordgo.InteractionCreate) {
			var page int64 = 1
			if len(i.ApplicationCommandData().Options) > 0 {
				page = i.ApplicationCommandData().Options[0].IntValue()
			}

			leaderboardCard, err := getLeaderboardCard(uint64(page))
			if err != nil {
				config.Logger.Errorw("failed get leaderboard card",
					"error", err,
				)
				return
			}

			var flags discordgo.MessageFlags
			if i.ChannelID != "488835227406565406" {
				flags = discordgo.MessageFlagsEphemeral
			}

			if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Embeds: []*discordgo.MessageEmbed{leaderboardCard},
					Flags:  flags,
					Components: []discordgo.MessageComponent{
						&discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								&discordgo.Button{
									Label:    "Previous Page",
									Style:    discordgo.SecondaryButton,
									Disabled: page <= 1,
									CustomID: fmt.Sprintf("leaderboard_page_%d", page-1),
								},
								&discordgo.Button{
									Label:    "Next Page",
									Style:    discordgo.SecondaryButton,
									Disabled: false,
									CustomID: fmt.Sprintf("leaderboard_page_%d", page+1),
								},
							},
						},
					},
				},
			}); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		},
	})

	discord.RegisterRegexComponent(regexp.MustCompile("leaderboard_page_(\\d+)"), func(session *discordgo.Session, i *discordgo.InteractionCreate, match []string) {
		owner := utils.GetUserFromMessageInteraction(i.Message.Interaction)
		user := utils.GetUserFromInteraction(i.Interaction)
		if owner.ID == user.ID {
			page, _ := strconv.ParseUint(match[1], 10, 64)

			leaderboardCard, err := getLeaderboardCard(page)
			if err != nil {
				config.Logger.Errorw("failed get leaderboard card",
					"error", err,
				)
				return
			}

			if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseUpdateMessage,
				Data: &discordgo.InteractionResponseData{
					Embeds: []*discordgo.MessageEmbed{leaderboardCard},
					Components: []discordgo.MessageComponent{
						&discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								&discordgo.Button{
									Label:    "Previous Page",
									Style:    discordgo.SecondaryButton,
									Disabled: page <= 1,
									CustomID: fmt.Sprintf("leaderboard_page_%d", page-1),
								},
								&discordgo.Button{
									Label:    "Next Page",
									Style:    discordgo.SecondaryButton,
									Disabled: false,
									CustomID: fmt.Sprintf("leaderboard_page_%d", page+1),
								},
							},
						},
					},
				},
			}); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		} else {
			if err := discord.Respond(i.Interaction, "You can't do that."); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		}
	})
}

func getLeaderboardCard(page uint64) (*discordgo.MessageEmbed, error) {
	var discordUsers []struct {
		database.DiscordUser
		GlobalRank uint64
	}
	if result := database.DB.Model(&database.DiscordUser{}).Select(
		"id, user_id, experience, (SELECT COUNT(*) FROM discord_users AS DU WHERE discord_users.experience < DU.experience AND DU.deleted_at IS NULL) AS GlobalRank",
	).Order("GlobalRank").Limit(10).Offset(int(10 * (page - 1))).Find(&discordUsers); result.Error != nil {
		return nil, result.Error
	}

	var description []string
	for _, discordUser := range discordUsers {
		username := fmt.Sprintf("<@%d>", discordUser.UserID)
		if user, err := discord.GetUser(discordUser.UserID); err == nil {
			username = user.String()
		}

		description = append(description, fmt.Sprintf(
			"> **%d**. %s - **%d**", discordUser.GlobalRank+1, username, getLevelForXP(discordUser.Experience),
		))
	}

	return &discordgo.MessageEmbed{
		Color: 0xaae4f9,
		Author: &discordgo.MessageEmbedAuthor{
			Name:    fmt.Sprintf("DISC-FF Leaderboard Page %d", page),
			IconURL: "https://cdn.discordapp.com/icons/224706012697985025/a_24d5284d77886a56da2d9525915f7bee.gif?size=100",
		},
		Description: strings.Join(description, "\n"),
	}, nil
}
