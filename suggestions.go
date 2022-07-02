package discffbot

import (
	"errors"
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func init() {
	commands = append(commands, &command{
		guilds: suggestionsGuilds(),
		command: &discordgo.ApplicationCommand{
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
		},
		handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			if sConfig, ok := config.Config.Suggestions[i.GuildID]; ok {
				var applicationCommandData = i.ApplicationCommandData().Options[0]
				switch applicationCommandData.Name {
				case "create":
					if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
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
					if !isAdmin(i.Interaction, &sConfig.Admins) {
						if err := interactionRespond(i.Interaction, "Oops, something gone wrong.\nYou don't have permission to run this command."); err != nil {
							config.Logger.Errorw("failed to respond to interaction",
								"error", err,
							)
						}
						return
					}

					var suggestion database.Suggestion
					if result := database.DB.Where("guild_id = ?", i.GuildID).First(&suggestion, applicationCommandData.Options[0].UintValue()); result.Error != nil {
						if errors.Is(result.Error, gorm.ErrRecordNotFound) {
							if err := interactionRespond(i.Interaction, "Suggestion does not exist."); err != nil {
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

					if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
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
							if err := interactionRespond(i.Interaction, "Suggestion does not exist."); err != nil {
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
						if err := interactionRespond(i.Interaction, "Failed to create suggestion embed."); err != nil {
							config.Logger.Errorw("failed to respond to interaction",
								"error", err,
							)
						}
						return
					}

					var components []discordgo.MessageComponent
					if isAdmin(i.Interaction, &sConfig.Admins) {
						var options []discordgo.SelectMenuOption
						for id, reaction := range sConfig.StatusReactions {
							status := database.Status(id)
							options = append(options, discordgo.SelectMenuOption{
								Label: status.String(),
								Value: fmt.Sprintf("%d", status),
								Emoji: discordgo.ComponentEmoji{
									ID:   reaction.ID,
									Name: reaction.Name,
								},
								Default: suggestion.Status == status,
							})
						}

						if len(options) > 0 {
							components = append(components, discordgo.ActionsRow{
								Components: []discordgo.MessageComponent{
									discordgo.SelectMenu{
										CustomID:    fmt.Sprintf("suggestion_status_%d", suggestion.ID),
										Placeholder: "Select a new status for this suggestion",
										Options:     options,
									},
								},
							})
						}
					}

					if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Embeds:     []*discordgo.MessageEmbed{suggestionEmbed},
							Components: components,
							Flags:      1 << 6,
						},
					}); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
				default:
					if err := interactionRespond(i.Interaction, "Oops, something gone wrong.\nHol' up, you aren't supposed to see this message."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
				}
			} else {
				if err := interactionRespond(i.Interaction, "Suggestions aren't enabled on this guild."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
			}
		},
	})

	for guildID, sConfig := range config.Config.Suggestions {
		cmdCount := 0
		for statusID, reaction := range sConfig.StatusReactions {
			if cmdCount++; cmdCount > 5 {
				break
			}

			status := database.Status(statusID)
			reaction := reaction
			commands = append(commands, &command{
				guilds: []string{guildID},
				command: &discordgo.ApplicationCommand{
					Name: status.String(),
					Type: discordgo.MessageApplicationCommand,
				},
				handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
					if !isAdmin(i.Interaction, &sConfig.Admins) {
						if err := interactionRespond(i.Interaction, "Oops, something gone wrong.\nYou don't have permission to run this command."); err != nil {
							config.Logger.Errorw("failed to respond to interaction",
								"error", err,
							)
						}
						return
					}

					for _, msg := range i.ApplicationCommandData().Resolved.Messages {
						var suggestion database.Suggestion
						if result := database.DB.Where("guild_id = ? AND channel_id = ? AND message_id = ?", guildID, msg.ChannelID, msg.ID).First(&suggestion); result.Error != nil {
							if errors.Is(result.Error, gorm.ErrRecordNotFound) {
								if err := interactionRespond(i.Interaction, "This message is not a suggestion."); err != nil {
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
						if result := database.DB.Model(&suggestion).Updates(database.Suggestion{Status: status}); result.Error != nil {
							config.Logger.Errorw("failed to update suggestion",
								"error", result.Error,
							)
							return
						}

						channelID := strconv.FormatUint(*suggestion.ChannelID, 10)
						messageID := strconv.FormatUint(*suggestion.MessageID, 10)

						var embedFields []*discordgo.MessageEmbedField
						if msg, err := s.ChannelMessage(channelID, messageID); err == nil {
							for _, reaction := range msg.Reactions {
								if !isVoteReaction(sConfig, *reaction.Emoji) {
									if err := s.MessageReactionsRemoveEmoji(channelID, messageID, reaction.Emoji.APIName()); err != nil {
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

						if err := s.MessageReactionAdd(channelID, messageID, fmt.Sprintf("%s:%s", reaction.Name, reaction.ID)); err != nil {
							config.Logger.Errorw("failed to add suggestion reaction",
								"error", err,
							)
						}

						var embeds []*discordgo.MessageEmbed
						if suggestionEmbed, err := getSuggestionEmbed(suggestion); err == nil {
							suggestionEmbed.Fields = embedFields
							embeds = append(embeds, suggestionEmbed)
						}

						if sConfig.LogChannelID != "" {
							user := getUserFromInteraction(i.Interaction)
							if _, err := s.ChannelMessageSendComplex(sConfig.LogChannelID, &discordgo.MessageSend{
								Content:         fmt.Sprintf("*%s changed suggestion status* **|** ``%s`` **➜** ``%s``", user.Mention(), oldStatus, status),
								Embeds:          embeds,
								AllowedMentions: &discordgo.MessageAllowedMentions{},
							}); err != nil {
								config.Logger.Errorw("failed to send message",
									"error", err,
								)
							}
						}

						if err := interactionRespond(i.Interaction, "Successfully changed suggestions status."); err != nil {
							config.Logger.Errorw("failed to respond to interaction",
								"error", err,
							)
						}
					}
				},
			})
		}
	}

	components["suggestion_create"] = func(s *discordgo.Session, i *discordgo.InteractionCreate) {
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

			userID, _ := strconv.ParseUint(getUserIDFromInteraction(i.Interaction), 10, 64)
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

			msg, err := s.ChannelMessageSendEmbed(sConfig.PostChannelID, suggestionEmbed)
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
				if err := s.MessageReactionAdd(msg.ChannelID, msg.ID, fmt.Sprintf("%s:%s", reaction.Name, reaction.ID)); err != nil {
					config.Logger.Errorw("failed to add suggestion reaction",
						"error", err,
					)
				}
			}

			if reaction, ok := sConfig.StatusReactions[int(suggestion.Status)]; ok {
				if err := s.MessageReactionAdd(msg.ChannelID, msg.ID, fmt.Sprintf("%s:%s", reaction.Name, reaction.ID)); err != nil {
					config.Logger.Errorw("failed to add suggestion reaction",
						"error", err,
					)
				}
			}

			if err := interactionRespond(i.Interaction, "Your suggestion has been submitted."); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		}
	}

	regexComponents[regexp.MustCompile("suggestion_edit_(\\d+)")] = func(s *discordgo.Session, i *discordgo.InteractionCreate, match []string) {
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
					if err := interactionRespond(i.Interaction, "Suggestion does not exist."); err != nil {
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
				if _, err := s.ChannelMessageEditComplex(&discordgo.MessageEdit{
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
				user := getUserFromInteraction(i.Interaction)
				msgLink := fmt.Sprintf("https://discord.com/channels/%d/%d/%d", suggestion.GuildID, *suggestion.ChannelID, *suggestion.MessageID)
				if _, err := s.ChannelMessageSendComplex(sConfig.LogChannelID, &discordgo.MessageSend{
					Content:         fmt.Sprintf("*%s edited suggestion #%d:*\n%s", user.Mention(), suggestion.ID, msgLink),
					AllowedMentions: &discordgo.MessageAllowedMentions{},
				}); err != nil {
					config.Logger.Errorw("failed to send channel message",
						"error", err,
					)
				}
			}

			if err := interactionRespond(i.Interaction, "The suggestion has been edited."); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		}
	}

	regexComponents[regexp.MustCompile("suggestion_status_(\\d+)")] = func(s *discordgo.Session, i *discordgo.InteractionCreate, match []string) {
		if sConfig, ok := config.Config.Suggestions[i.GuildID]; ok {
			statusID, _ := strconv.ParseUint(i.MessageComponentData().Values[0], 10, 64)
			if reaction, ok := sConfig.StatusReactions[int(statusID)]; ok {
				status := database.Status(statusID)

				var suggestion database.Suggestion
				if result := database.DB.Where("guild_id = ?", i.GuildID).First(&suggestion, match[1]); result.Error != nil {
					if errors.Is(result.Error, gorm.ErrRecordNotFound) {
						if err := interactionRespond(i.Interaction, "Suggestion does not exist."); err != nil {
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
				if result := database.DB.Model(&suggestion).Updates(database.Suggestion{Status: status}); result.Error != nil {
					config.Logger.Errorw("failed to update suggestion",
						"error", result.Error,
					)
					return
				}

				channelID := strconv.FormatUint(*suggestion.ChannelID, 10)
				messageID := strconv.FormatUint(*suggestion.MessageID, 10)

				var embedFields []*discordgo.MessageEmbedField
				if msg, err := s.ChannelMessage(channelID, messageID); err == nil {
					for _, reaction := range msg.Reactions {
						if !isVoteReaction(sConfig, *reaction.Emoji) {
							if err := s.MessageReactionsRemoveEmoji(channelID, messageID, reaction.Emoji.APIName()); err != nil {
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

				if err := s.MessageReactionAdd(channelID, messageID, fmt.Sprintf("%s:%s", reaction.Name, reaction.ID)); err != nil {
					config.Logger.Errorw("failed to add suggestion reaction",
						"error", err,
					)
				}

				var embeds []*discordgo.MessageEmbed
				if suggestionEmbed, err := getSuggestionEmbed(suggestion); err == nil {
					suggestionEmbed.Fields = embedFields
					embeds = append(embeds, suggestionEmbed)
				}

				if sConfig.LogChannelID != "" {
					user := getUserFromInteraction(i.Interaction)
					if _, err := s.ChannelMessageSendComplex(sConfig.LogChannelID, &discordgo.MessageSend{
						Content:         fmt.Sprintf("*%s changed suggestion #%d status* **|** ``%s`` **➜** ``%s``", user.Mention(), suggestion.ID, oldStatus, status),
						Embeds:          embeds,
						AllowedMentions: &discordgo.MessageAllowedMentions{},
					}); err != nil {
						config.Logger.Errorw("failed to send channel message",
							"error", err,
						)
					}
				}

				if err := interactionRespond(i.Interaction, "Successfully changed suggestions status."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
			}
		}
	}

	handlers = append(handlers, handler{f: func(s *discordgo.Session, reaction *discordgo.MessageReactionAdd) {
		if sConfig, ok := config.Config.Suggestions[reaction.GuildID]; ok {
			if reaction.UserID == s.State.User.ID {
				return
			}

			var suggestion database.Suggestion
			if result := database.DB.Where("guild_id = ? AND channel_id = ? AND message_id = ?", reaction.GuildID, reaction.ChannelID, reaction.MessageID).First(&suggestion); result.Error != nil {
				if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
					config.Logger.Errorw("failed to find suggestion",
						"error", result.Error,
					)
				}
				return
			}

			if !isVoteReaction(sConfig, reaction.Emoji) {
				if err := s.MessageReactionRemove(reaction.ChannelID, reaction.MessageID, reaction.Emoji.APIName(), reaction.UserID); err != nil {
					config.Logger.Errorw("failed to remove message reaction",
						"error", err,
					)
				}
			}
		}
	}})

	handlers = append(handlers, handler{f: func(s *discordgo.Session, msg *discordgo.MessageDelete) {
		if _, ok := config.Config.Suggestions[msg.GuildID]; ok {
			if result := database.DB.Where("guild_id = ? AND channel_id = ? AND message_id = ?", msg.GuildID, msg.ChannelID, msg.ID).Delete(&database.Suggestion{}); result.Error != nil {
				config.Logger.Errorw("failed to soft delete suggestion",
					"error", result.Error,
				)
			}
		}
	}})
}

func getSuggestionEmbed(suggestion database.Suggestion) (*discordgo.MessageEmbed, error) {
	user, err := session.User(strconv.FormatUint(suggestion.UserID, 10))
	if err != nil {
		return nil, err
	}

	return &discordgo.MessageEmbed{
		Color: 0x00adee,
		Author: &discordgo.MessageEmbedAuthor{
			Name:    user.String(),
			IconURL: user.AvatarURL(""),
		},
		Title:       suggestion.Title,
		Description: suggestion.Description,
		Footer: &discordgo.MessageEmbedFooter{
			Text: fmt.Sprintf("Suggestion #%d", suggestion.ID),
		},
		Timestamp: suggestion.CreatedAt.Format(time.RFC3339),
	}, nil
}

func suggestionsGuilds() []string {
	var guilds []string
	for guild := range config.Config.Suggestions {
		guilds = append(guilds, guild)
	}
	return guilds
}

func isVoteReaction(sConfig config.Suggestions, emoji discordgo.Emoji) bool {
	for _, emote := range sConfig.VoteReactions {
		if emote.ID == emoji.ID {
			return true
		}
	}
	return false
}
