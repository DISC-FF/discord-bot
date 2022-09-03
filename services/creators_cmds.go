package services

import (
	"bytes"
	"encoding/json"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/DISC-FF/discord-bot/utils"
	"github.com/bwmarrin/discordgo"
	"strconv"
)

func init() {
	var command = &discordgo.ApplicationCommand{
		Name:        "creators",
		Type:        discordgo.ChatApplicationCommand,
		Description: "Interact with the content creators system",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        "list",
				Description: "Get a list of content creators",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
			{
				Name:        "dump",
				Description: "Get a dump of content creators",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
		},
	}

	var handler = func(session *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.ApplicationCommandData().Options[0].Name {
		case "list":
			var creators []database.ContentCreator
			if db := database.DB.Find(&creators); db.Error != nil {
				config.Logger.Errorw("failed to query database for content creators",
					"error", db.Error,
				)
			}

			var options []discordgo.SelectMenuOption
			for _, creator := range creators {
				if ytChannel, err := getYTChannel(creator.YTChannelID); err == nil {
					ytSubscribers := strconv.FormatUint(ytChannel.Statistics.SubscriberCount, 10)
					if user, err := discord.GetUser(creator.UserID); err == nil {
						options = append(options, discordgo.SelectMenuOption{
							Label:       ytChannel.Snippet.Title + " (" + ytSubscribers + " subs)",
							Value:       creator.YTChannelID,
							Description: user.String(),
						})
					} else {
						config.Logger.Errorw("failed to fetch discord user info",
							"userID", creator.UserID,
							"error", err,
						)
					}
				} else {
					config.Logger.Errorw("failed to query youtube for channel info",
						"channelID", creator.YTChannelID,
						"error", err,
					)
				}
			}

			if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Select a YouTube channel for more information:",
					Flags:   discordgo.MessageFlagsEphemeral,
					Components: []discordgo.MessageComponent{
						discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								discordgo.SelectMenu{
									CustomID:    "select_youtuber_info",
									Placeholder: "Select one of the YouTube channels 👇",
									Options:     options,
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
		case "dump":
			if !utils.IsAdmin(i.Interaction, nil) {
				if err := discord.Respond(i.Interaction, "Oops, something gone wrong.\nYou don't have permission to run this command."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
			}

			var creators []database.ContentCreator
			if db := database.DB.Find(&creators); db.Error != nil {
				config.Logger.Errorw("failed to query database for content creators",
					"error", db.Error,
				)
				return
			}

			b, err := json.MarshalIndent(creators, "", "  ")
			if err != nil {
				config.Logger.Errorw("failed to marshal content creators",
					"error", err,
				)
				return
			}

			if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Flags: 1 << 6,
					Files: []*discordgo.File{{
						Name:        "content_creators.json",
						ContentType: "application/json",
						Reader:      bytes.NewReader(b),
					}},
				},
			}); err != nil {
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
	}

	for guild := range config.Config.Creators.GuildChannels {
		discord.RegisterCommand(&discord.Command{
			GuildID: guild,
			Command: command,
			Handler: handler,
		})
	}

	discord.RegisterComponent("select_youtuber_info", func(session *discordgo.Session, i *discordgo.InteractionCreate) {
		ytChannelID := i.MessageComponentData().Values[0]
		if ytChannel, err := getYTChannel(ytChannelID); err == nil {
			ytDescription := ytChannel.Snippet.Description
			if ytDescription == "" {
				ytDescription = "Channel doesn't have a description :#"
			}
			if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Flags: 1 << 6,
					Embeds: []*discordgo.MessageEmbed{{
						Type:  discordgo.EmbedTypeRich,
						Color: 16711680,
						Title: ytChannel.Snippet.Title,
						URL:   "https://youtube.com/channel/" + ytChannelID,
						Thumbnail: &discordgo.MessageEmbedThumbnail{
							URL:    ytChannel.Snippet.Thumbnails.High.Url,
							Width:  int(ytChannel.Snippet.Thumbnails.High.Width),
							Height: int(ytChannel.Snippet.Thumbnails.High.Height),
						},
						Fields: []*discordgo.MessageEmbedField{
							{
								Name:   "Description",
								Value:  ytDescription,
								Inline: false,
							},
							{
								Name:   "Subscribers",
								Value:  strconv.FormatUint(ytChannel.Statistics.SubscriberCount, 10),
								Inline: true,
							},
							{
								Name:   "Videos",
								Value:  strconv.FormatUint(ytChannel.Statistics.VideoCount, 10),
								Inline: true,
							},
							{
								Name:   "Views",
								Value:  strconv.FormatUint(ytChannel.Statistics.ViewCount, 10),
								Inline: true,
							},
						},
					}},
				},
			}); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		} else {
			config.Logger.Errorw("failed to query youtube for channel info",
				"channelID", ytChannelID,
				"error", err,
			)
		}
	})
}
