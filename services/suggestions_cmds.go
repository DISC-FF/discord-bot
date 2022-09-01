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
	"regexp"
	"strconv"
	"strings"
	"time"
)

func init() {
	var suggestCommand = &discordgo.ApplicationCommand{
		Name:        "suggestions",
		Type:        discordgo.ChatApplicationCommand,
		Description: "Interact with the suggestions system",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        "create",
				Description: "Create a suggestion",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
			{
				Name:        "edit",
				Description: "Edit a suggestion",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{
						Name:        "suggestion",
						Description: "Suggestion ID",
						Type:        discordgo.ApplicationCommandOptionInteger,
						Required:    true,
					},
				},
			},
			{
				Name:        "view",
				Description: "View a suggestion",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{
						Name:        "suggestion",
						Description: "Suggestion ID",
						Type:        discordgo.ApplicationCommandOptionInteger,
						Required:    true,
					},
				},
			},
		},
	}

	var suggestHandler = func(session *discordgo.Session, i *discordgo.InteractionCreate) {
		if sConfig, ok := config.Config.Suggestions[i.GuildID]; ok {
			var applicationCommandData = i.ApplicationCommandData().Options[0]
			switch applicationCommandData.Name {
			case "create":
				if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseModal,
					Data: &discordgo.InteractionResponseData{
						CustomID: "suggestion_create",
						Title:    "Create a Suggestion",
						Components: []discordgo.MessageComponent{
							discordgo.ActionsRow{
								Components: []discordgo.MessageComponent{
									discordgo.TextInput{
										CustomID:  "title",
										Label:     "Title",
										Style:     discordgo.TextInputShort,
										Required:  true,
										MaxLength: 96,
									},
								},
							},
							discordgo.ActionsRow{
								Components: []discordgo.MessageComponent{
									discordgo.TextInput{
										CustomID:  "description",
										Label:     "Describe your suggestion",
										Style:     discordgo.TextInputParagraph,
										Required:  true,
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
			case "edit":
				if !utils.IsAdmin(i.Interaction, &sConfig.Admins) {
					if err := discord.Respond(i.Interaction, "Oops, something gone wrong.\nYou don't have permission to run this command."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
					return
				}

				var suggestion database.Suggestion
				if result := database.DB.Where("guild_id = ?", i.GuildID).First(&suggestion, applicationCommandData.Options[0].UintValue()); result.Error != nil {
					if errors.Is(result.Error, gorm.ErrRecordNotFound) {
						if err := discord.Respond(i.Interaction, "Suggestion does not exist."); err != nil {
							config.Logger.Errorw("failed to respond to interaction",
								"error", err,
							)
						}
						return
					}

					config.Logger.Errorw("failed to query database",
						"error", result.Error,
					)
					return
				}

				if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseModal,
					Data: &discordgo.InteractionResponseData{
						CustomID: fmt.Sprintf("suggestion_edit_%d", suggestion.ID),
						Title:    "Edit a Suggestion",
						Components: []discordgo.MessageComponent{
							discordgo.ActionsRow{
								Components: []discordgo.MessageComponent{
									discordgo.TextInput{
										CustomID:  "title",
										Label:     "Title",
										Style:     discordgo.TextInputShort,
										Required:  true,
										MaxLength: 96,
										Value:     suggestion.Title,
									},
								},
							},
							discordgo.ActionsRow{
								Components: []discordgo.MessageComponent{
									discordgo.TextInput{
										CustomID:  "description",
										Label:     "Describe your suggestion",
										Style:     discordgo.TextInputParagraph,
										Required:  true,
										MinLength: 16,
										MaxLength: 512,
										Value:     suggestion.Description,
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
			case "view":
				var suggestion database.Suggestion
				if result := database.DB.Where("guild_id = ?", i.GuildID).First(&suggestion, applicationCommandData.Options[0].UintValue()); result.Error != nil {
					if errors.Is(result.Error, gorm.ErrRecordNotFound) {
						if err := discord.Respond(i.Interaction, "Suggestion does not exist."); err != nil {
							config.Logger.Errorw("failed to respond to interaction",
								"error", err,
							)
						}
						return
					}

					config.Logger.Errorw("failed to query database",
						"error", result.Error,
					)
					return
				}

				suggestionEmbed, err := getSuggestionEmbed(suggestion)
				if err != nil {
					if err := discord.Respond(i.Interaction, "Failed to create suggestion embed."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
					return
				}

				if err := discord.RespondWithEmbed(i.Interaction, suggestionEmbed); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
			default:
				if err := discord.Respond(i.Interaction, "Oops, something gone wrong.\nHol' up, you aren't supposed to see this message."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
			}
		} else {
			if err := discord.Respond(i.Interaction, "Suggestions aren't enabled on this guild."); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		}
	}

	var statusCommands []struct {
		command *discordgo.ApplicationCommand
		handler func(session *discordgo.Session, i *discordgo.InteractionCreate)
	}
	for _, status := range database.AllSuggestionStatus {
		status := status

		statusCommands = append(statusCommands, struct {
			command *discordgo.ApplicationCommand
			handler func(session *discordgo.Session, i *discordgo.InteractionCreate)
		}{command: &discordgo.ApplicationCommand{
			Name: status.String(),
			Type: discordgo.MessageApplicationCommand,
		}, handler: func(session *discordgo.Session, i *discordgo.InteractionCreate) {
			if sConfig, ok := config.Config.Suggestions[i.GuildID]; ok {
				if !utils.IsAdmin(i.Interaction, &sConfig.Admins) {
					if err := discord.Respond(i.Interaction, "Oops, something gone wrong.\nYou don't have permission to run this command."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
					return
				}

				for _, msg := range i.ApplicationCommandData().Resolved.Messages {
					var suggestion database.Suggestion
					if result := database.DB.Where("guild_id = ? AND channel_id = ? AND message_id = ?", i.GuildID, msg.ChannelID, msg.ID).First(&suggestion); result.Error != nil {
						if errors.Is(result.Error, gorm.ErrRecordNotFound) {
							if err := discord.Respond(i.Interaction, "This message is not a suggestion."); err != nil {
								config.Logger.Errorw("failed to respond to interaction",
									"error", err,
								)
							}
							return
						}

						config.Logger.Errorw("failed to query database",
							"error", result.Error,
						)
						return
					}

					oldStatus := suggestion.Status
					if result := database.DB.Model(&suggestion).Update("status", status); result.Error != nil {
						config.Logger.Errorw("failed to update suggestion",
							"error", result.Error,
						)
						return
					}

					channelID := strconv.FormatUint(*suggestion.ChannelID, 10)
					messageID := strconv.FormatUint(*suggestion.MessageID, 10)

					var embedFields []*discordgo.MessageEmbedField
					if msg, err := session.ChannelMessage(channelID, messageID); err == nil {
						for _, reaction := range msg.Reactions {
							if !isVoteReaction(sConfig, *reaction.Emoji) {
								if err := session.MessageReactionsRemoveEmoji(channelID, messageID, reaction.Emoji.APIName()); err != nil {
									config.Logger.Errorw("failed to remove message reaction emoji",
										"error", err,
									)
								}
							} else {
								embedFields = append(embedFields, &discordgo.MessageEmbedField{
									Name:   reaction.Emoji.MessageFormat(),
									Value:  fmt.Sprintf("%d", reaction.Count),
									Inline: true,
								})
							}
						}
					}

					if name, id := status.Reaction(); name != "" {
						if err := session.MessageReactionAdd(channelID, messageID, fmt.Sprintf("%s:%d", name, id)); err != nil {
							config.Logger.Errorw("failed to add suggestion reaction",
								"error", err,
							)
						}
					}

					var embeds []*discordgo.MessageEmbed
					if suggestionEmbed, err := getSuggestionEmbed(suggestion); err == nil {
						suggestionEmbed.Fields = embedFields
						embeds = append(embeds, suggestionEmbed)
					}

					if sConfig.LogChannelID != "" {
						user := utils.GetUserFromInteraction(i.Interaction)
						if _, err := session.ChannelMessageSendComplex(sConfig.LogChannelID, &discordgo.MessageSend{
							Content:         fmt.Sprintf("*%s changed suggestion status* **|** ``%s`` **➜** ``%s``", user.Mention(), oldStatus, status),
							Embeds:          embeds,
							AllowedMentions: &discordgo.MessageAllowedMentions{},
						}); err != nil {
							config.Logger.Errorw("failed to send message",
								"error", err,
							)
						}
					}

					if err := discord.Respond(i.Interaction, "Successfully changed suggestions status."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
				}
			} else {
				if err := discord.Respond(i.Interaction, "Suggestions aren't enabled on this guild."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
			}
		}})
	}

	for guildID := range config.Config.Suggestions {
		discord.RegisterCommand(&discord.Command{
			GuildID: guildID,
			Command: suggestCommand,
			Handler: suggestHandler,
		})

		for _, statusCmd := range statusCommands {
			discord.RegisterCommand(&discord.Command{
				GuildID: guildID,
				Command: statusCmd.command,
				Handler: statusCmd.handler,
			})
		}
	}

	discord.RegisterComponent("suggestion_create", func(session *discordgo.Session, i *discordgo.InteractionCreate) {
		if sConfig, ok := config.Config.Suggestions[i.GuildID]; ok {
			modalData := i.ModalSubmitData()

			title := modalData.Components[0].(*discordgo.ActionsRow).Components[0].(*discordgo.TextInput).Value
			if title = strings.Trim(title, " "); title == "" {
				return
			}

			description := modalData.Components[1].(*discordgo.ActionsRow).Components[0].(*discordgo.TextInput).Value
			if description = strings.Trim(description, " "); description == "" {
				return
			}

			userID, _ := strconv.ParseUint(utils.GetUserIDFromInteraction(i.Interaction), 10, 64)
			guildID, _ := strconv.ParseUint(i.GuildID, 10, 64)
			suggestion := database.Suggestion{
				Title: title, Description: description,
				UserID: userID, GuildID: guildID, ChannelID: nil, MessageID: nil,
				UpdatedAt: time.Now(), CreatedAt: time.Now(),
			}
			if result := database.DB.Create(&suggestion); result.Error != nil {
				config.Logger.Errorw("failed to create suggestion",
					"error", result.Error,
				)
				return
			}

			suggestionEmbed, err := getSuggestionEmbed(suggestion)
			if err != nil {
				config.Logger.Errorw("failed to create suggestion embed",
					"error", err,
				)

				if result := database.DB.Delete(&suggestion); result.Error != nil {
					config.Logger.Errorw("failed to soft delete suggestion",
						"error", result.Error,
					)
				}
				return
			}

			msg, err := session.ChannelMessageSendEmbed(sConfig.PostChannelID, suggestionEmbed)
			if err != nil {
				config.Logger.Errorw("failed to send suggestion message",
					"error", err,
				)

				if result := database.DB.Delete(&suggestion); result.Error != nil {
					config.Logger.Errorw("failed to soft delete suggestion",
						"error", result.Error,
					)
				}
				return
			}

			channelID, _ := strconv.ParseUint(msg.ChannelID, 10, 64)
			messageID, _ := strconv.ParseUint(msg.ID, 10, 64)
			if result := database.DB.Model(&suggestion).Updates(database.Suggestion{
				ChannelID: &channelID, MessageID: &messageID,
			}); result.Error != nil {
				config.Logger.Errorw("failed to update suggestion",
					"error", result.Error,
				)
				return
			}

			for _, reaction := range sConfig.VoteReactions {
				if err := session.MessageReactionAdd(msg.ChannelID, msg.ID, fmt.Sprintf("%s:%s", reaction.Name, reaction.ID)); err != nil {
					config.Logger.Errorw("failed to add suggestion reaction",
						"error", err,
					)
				}
			}

			if name, id := suggestion.Status.Reaction(); name != "" {
				if err := session.MessageReactionAdd(msg.ChannelID, msg.ID, fmt.Sprintf("%s:%d", name, id)); err != nil {
					config.Logger.Errorw("failed to add suggestion reaction",
						"error", err,
					)
				}
			}

			if err := discord.Respond(i.Interaction, "Your suggestion has been submitted."); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		}
	})

	discord.RegisterRegexComponent(regexp.MustCompile("suggestion_edit_(\\d+)"), func(session *discordgo.Session, i *discordgo.InteractionCreate, match []string) {
		if sConfig, ok := config.Config.Suggestions[i.GuildID]; ok {
			modalData := i.ModalSubmitData()

			title := modalData.Components[0].(*discordgo.ActionsRow).Components[0].(*discordgo.TextInput).Value
			if title = strings.Trim(title, " "); title == "" {
				return
			}

			description := modalData.Components[1].(*discordgo.ActionsRow).Components[0].(*discordgo.TextInput).Value
			if description = strings.Trim(description, " "); description == "" {
				return
			}

			var suggestion database.Suggestion
			if result := database.DB.Where("guild_id = ?", i.GuildID).First(&suggestion, match[1]); result.Error != nil {
				if errors.Is(result.Error, gorm.ErrRecordNotFound) {
					if err := discord.Respond(i.Interaction, "Suggestion does not exist."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
					return
				}

				config.Logger.Errorw("failed to query database",
					"error", result.Error,
				)
				return
			}

			if result := database.DB.Model(&suggestion).Updates(database.Suggestion{
				Title: title, Description: description,
			}); result.Error != nil {
				config.Logger.Errorw("failed to query database",
					"error", result.Error,
				)
				return
			}

			if suggestionEmbed, err := getSuggestionEmbed(suggestion); err == nil {
				if _, err := session.ChannelMessageEditComplex(&discordgo.MessageEdit{
					Embeds:  []*discordgo.MessageEmbed{suggestionEmbed},
					ID:      strconv.FormatUint(*suggestion.MessageID, 10),
					Channel: strconv.FormatUint(*suggestion.ChannelID, 10),
				}); err != nil {
					config.Logger.Errorw("failed to edit channel message",
						"error", err,
					)
				}
			}

			if sConfig.LogChannelID != "" {
				user := utils.GetUserFromInteraction(i.Interaction)
				msgLink := fmt.Sprintf("https://discord.com/channels/%d/%d/%d", suggestion.GuildID, *suggestion.ChannelID, *suggestion.MessageID)
				if _, err := session.ChannelMessageSendComplex(sConfig.LogChannelID, &discordgo.MessageSend{
					Content:         fmt.Sprintf("*%s edited suggestion #%d:*\n%s", user.Mention(), suggestion.ID, msgLink),
					AllowedMentions: &discordgo.MessageAllowedMentions{},
				}); err != nil {
					config.Logger.Errorw("failed to send channel message",
						"error", err,
					)
				}
			}

			if err := discord.Respond(i.Interaction, "The suggestion has been edited."); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		}
	})
}
