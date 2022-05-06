package discffbot

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/bwmarrin/discordgo"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	ytService *youtube.Service
	lastCheck time.Time
)

func init() {
	service, err := youtube.NewService(context.Background(), option.WithAPIKey(config.Config.Creators.YouTubeApiKey))
	if err != nil {
		config.Logger.Fatalw("failed to create youtube service",
			"error", err,
		)
	}
	ytService = service

	if b, err := os.ReadFile(".lastcheck"); err == nil {
		if lastCheck, err = time.Parse(time.RFC3339, string(b)); err != nil {
			lastCheck = time.Now().UTC()
		}
	} else {
		lastCheck = time.Now().UTC()
	}

	handlers = append(handlers, handler{f: func(s *discordgo.Session, _ *discordgo.Ready) {
		if _, err := scheduler.Cron("*/5 * * * *").SingletonMode().Do(func() {
			config.Logger.Debugw("looking for new content creators videos",
				"lastCheck", lastCheck,
			)

			var creators []database.ContentCreator
			if db := database.DB.Find(&creators); db.Error != nil {
				config.Logger.Errorw("failed to query database for content creators",
					"error", db.Error,
				)
				return
			}

			for _, creator := range creators {
				limiter.HasOrCreateKey("yt-"+creator.YTChannelID, 1, time.Hour*12)

				if do, err := ytService.PlaylistItems.List([]string{
					"id", "snippet", "ContentDetails",
				}).PlaylistId(creator.YTPlaylistID).MaxResults(5).Do(); err != nil {
					config.Logger.Errorw("got error while querying playlist items",
						"channelID", creator.YTChannelID,
						"playlistID", creator.YTPlaylistID,
						"error", err,
					)
				} else {
					for _, video := range do.Items {
						if videoTime, err := time.Parse(time.RFC3339, video.ContentDetails.VideoPublishedAt); err != nil {
							config.Logger.Errorw("failed to parse video publishedAt time",
								"channelID", creator.YTChannelID,
								"videoID", video.ContentDetails.VideoId,
								"publishedAt", video.ContentDetails.VideoPublishedAt,
								"error", err,
							)
						} else if videoTime.After(lastCheck) {
							for _, keyword := range config.Config.Creators.SearchCriteria {
								if strings.Contains(strings.ToLower(video.Snippet.Title), keyword) ||
									strings.Contains(strings.ToLower(video.Snippet.Description), keyword) {
									config.Logger.Infow("found new content creator video",
										"channelID", creator.YTChannelID,
										"id", video.ContentDetails.VideoId,
										"title", video.Snippet.Title,
										"publishedAt", video.ContentDetails.VideoPublishedAt,
									)

									if allow, _ := limiter.ShouldAllow("yt-"+creator.YTChannelID, 1); !allow {
										config.Logger.Infow("video hit the rate limit",
											"channelID", creator.YTChannelID,
											"id", video.ContentDetails.VideoId,
											"title", video.Snippet.Title,
											"publishedAt", video.ContentDetails.VideoPublishedAt,
										)
									} else {
										link := "https://youtu.be/" + video.ContentDetails.VideoId
										msg := "New video from ``" + video.Snippet.ChannelTitle + "`` " + link
										for _, channels := range config.Config.Creators.GuildChannels {
											for _, channelID := range channels {
												if _, err := session.ChannelMessageSend(channelID, msg); err != nil {
													config.Logger.Errorw("failed to send message",
														"error", err,
													)
												}
											}
										}
									}

									break
								}
							}
						}
					}
				}
			}

			lastCheck = time.Now().UTC()
			if err := os.WriteFile(".lastcheck", []byte(lastCheck.Format(time.RFC3339)), 0o644); err != nil {
				config.Logger.Errorw("failed to write lastCheck file",
					"error", err,
				)
			}
		}); err != nil {
			config.Logger.Errorw("failed to create content creators check job",
				"error", err,
			)
		}
	}, once: true})

	commands = append(commands, &command{
		guilds: creatorsGuilds(),
		command: &discordgo.ApplicationCommand{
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
		},
		handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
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
						if user, err := s.User(strconv.FormatUint(creator.UserID, 10)); err == nil {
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

				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Select a YouTube channel for more information:",
						Flags:   1 << 6,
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
				if !isGlobalAdmin(getUserIDFromInteraction(i.Interaction)) {
					if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "Oops, something gone wrong.\nYou don't have permission to run this command.",
							Flags:   1 << 6,
						},
					}); err != nil {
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

				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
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
	})

	components["select_youtuber_info"] = func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		ytChannelID := i.MessageComponentData().Values[0]
		if ytChannel, err := getYTChannel(ytChannelID); err == nil {
			ytDescription := ytChannel.Snippet.Description
			if ytDescription == "" {
				ytDescription = "Channel doesn't have a description :#"
			}
			if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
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
	}
}

func getYTChannel(ytChannelID string) (*youtube.Channel, error) {
	var cacheKey = "yt-" + ytChannelID
	if ytChannel, err := cache.Get(cacheKey); err == nil {
		return ytChannel.(*youtube.Channel), nil
	} else {
		if do, err := ytService.Channels.List([]string{
			"id", "snippet", "statistics",
		}).Id(ytChannelID).Do(); err == nil {
			ytChannel := do.Items[0]
			_ = cache.SetWithTTL(cacheKey, ytChannel, 1*time.Hour)
			return ytChannel, nil
		} else {
			return nil, err
		}
	}
}

func creatorsGuilds() []string {
	var guilds []string
	for guild := range config.Config.Creators.GuildChannels {
		guilds = append(guilds, guild)
	}
	return guilds
}
