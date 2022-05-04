package discffbot

import (
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
	"regexp"
	"strconv"
	"time"
)

func init() {
	handlers = append(handlers, handler{f: func(s *discordgo.Session, r *discordgo.MessageReactionAdd) {
		if sConfig, ok := config.Config.Suggestions[r.GuildID]; ok {
			if r.UserID == s.State.User.ID {
				return
			}

			var suggestion database.Suggestion
			if result := database.DB.Where("guild_id = ? AND channel_id = ? AND message_id = ?", r.GuildID, r.ChannelID, r.MessageID).First(&suggestion); result.Error != nil {
				if result.Error != gorm.ErrRecordNotFound {
					config.Logger.Errorw("failed to find suggestion",
						"error", result.Error,
					)
				}
				return
			}

			if _, ok := sConfig.Reactions[r.Emoji.ID]; !ok {
				if err := s.MessageReactionRemove(r.ChannelID, r.MessageID, r.Emoji.APIName(), r.UserID); err != nil {
					config.Logger.Errorw("failed to remove message reaction",
						"error", err,
					)
				}
			}
		}
	}})

	commands["suggestions"] = command{
		guilds: suggestionsGuilds(),
		command: &discordgo.ApplicationCommand{
			Description: "Interact with the suggestions system",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "create",
					Description: "Create a suggestion",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
				},
			},
		},
		handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			var applicationCommandData = i.ApplicationCommandData().Options[0]
			switch applicationCommandData.Name {
			case "create":
				if _, ok := config.Config.Suggestions[i.GuildID]; !ok {
					if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "Suggestions aren't enabled on this guild.",
							Flags:   1 << 6,
						},
					}); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
					return
				}

				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseModal,
					Data: &discordgo.InteractionResponseData{
						CustomID: fmt.Sprintf("report_comment_%s", getUserIDFromInteraction(i.Interaction)),
						Title:    "Create a Suggestion",
						Components: []discordgo.MessageComponent{
							discordgo.ActionsRow{
								Components: []discordgo.MessageComponent{
									discordgo.TextInput{
										CustomID:  "title",
										Label:     "Title",
										Style:     discordgo.TextInputShort,
										Required:  true,
										MaxLength: 48,
									},
								},
							},
							discordgo.ActionsRow{
								Components: []discordgo.MessageComponent{
									discordgo.TextInput{
										CustomID:  "description",
										Label:     "Describe your suggestion",
										Style:     discordgo.TextInputParagraph,
										Required:  false,
										MinLength: 16,
										MaxLength: 512,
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
			default:
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Oops, something gone wrong.\nHol' up, you aren't supposed to see this message.",
						Flags:   1 << 6,
					},
				}); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
			}
		},
	}

	regexComponents[regexp.MustCompile("report_comment_(\\d+)")] = func(s *discordgo.Session, i *discordgo.InteractionCreate, match []string) {
		if sConfig, ok := config.Config.Suggestions[i.GuildID]; ok {
			title := i.ModalSubmitData().Components[0].(*discordgo.ActionsRow).Components[0].(*discordgo.TextInput).Value
			description := i.ModalSubmitData().Components[1].(*discordgo.ActionsRow).Components[0].(*discordgo.TextInput).Value

			user, err := s.User(match[1])
			if err != nil {
				return
			}

			userID, _ := strconv.ParseUint(user.ID, 10, 64)
			guildID, _ := strconv.ParseUint(i.GuildID, 10, 64)
			suggestion := database.Suggestion{Title: title, Description: description, UserID: userID, GuildID: guildID}
			if result := database.DB.Create(&suggestion); result.Error != nil {
				config.Logger.Errorw("failed to create suggestion",
					"error", result.Error,
				)
				return
			}

			msg, err := s.ChannelMessageSendEmbed(sConfig.ChannelID, &discordgo.MessageEmbed{
				Color: 0x00adee,
				Author: &discordgo.MessageEmbedAuthor{
					Name:    user.String(),
					IconURL: user.AvatarURL(""),
				},
				Title:       title,
				Description: description,
				Footer: &discordgo.MessageEmbedFooter{
					Text: fmt.Sprintf("Suggestion #%d", suggestion.ID),
				},
				Timestamp: time.Now().Format(time.RFC3339),
			})
			if err != nil {
				config.Logger.Errorw("failed to send suggestion message",
					"error", err,
				)
				return
			}

			channelID, _ := strconv.ParseUint(msg.ChannelID, 10, 64)
			messageID, _ := strconv.ParseUint(msg.ID, 10, 64)
			if result := database.DB.Model(&suggestion).Updates(database.Suggestion{
				ChannelID: channelID, MessageID: messageID,
			}); result.Error != nil {
				config.Logger.Errorw("failed to update suggestion",
					"error", result.Error,
				)
				return
			}

			for id, name := range sConfig.Reactions {
				if err := s.MessageReactionAdd(msg.ChannelID, msg.ID, fmt.Sprintf("%s:%s", name, id)); err != nil {
					config.Logger.Errorw("failed to add suggestion reaction",
						"error", err,
					)
				}
			}

			if err := s.MessageReactionAdd(msg.ChannelID, msg.ID, "UnderReview:740767925975122011"); err != nil {
				config.Logger.Errorw("failed to add suggestion reaction",
					"error", err,
				)
			}

			if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Your suggestion has been sent.",
					Flags:   1 << 6,
				},
			}); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		}
	}
}
