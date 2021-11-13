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
	service, err := youtube.NewService(context.Background(), option.WithAPIKey(config.Config.Bot.Creators.YouTubeApiKey))
	if err != nil {
		config.Logger.Fatalw("failed to create youtube service",
			"error", err,
		)
	}
	ytService = service

	if b, err := os.ReadFile(".lastcheck"); err == nil {
		if lastCheck, err = time.Parse(time.RFC3339, string(b)); err != nil {
			lastCheck = time.Now()
		}
	} else {
		lastCheck = time.Now()
	}

	handlers = append(handlers, handler{f: func(s *discordgo.Session, msg *discordgo.MessageCreate) {
		args := strings.Split(msg.Content, " ")
		if isAdmin(msg.Author.ID) && strings.EqualFold(args[0], "!creators") {
			messageRef := &discordgo.MessageReference{
				MessageID: msg.ID,
				ChannelID: msg.ChannelID,
				GuildID:   msg.GuildID,
			}
			if len(args) <= 1 {
				if _, err := s.ChannelMessageSendReply(msg.ChannelID, "Invalid command arguments.", messageRef); err != nil {
					config.Logger.Errorw("failed to send message",
						"error", err,
					)
				}
				return
			}

			if strings.EqualFold(args[1], "dump") {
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

				if _, err := s.ChannelMessageSendComplex(msg.ChannelID, &discordgo.MessageSend{
					Content:   "Content creators dump:",
					Reference: messageRef,
					Files: []*discordgo.File{{
						Name:        "content_creators.json",
						ContentType: "application/json",
						Reader:      bytes.NewReader(b),
					}},
				}); err != nil {
					config.Logger.Errorw("failed to send message",
						"error", err,
					)
				}
			} else if strings.EqualFold(args[1], "list") {
				var creators []database.ContentCreator
				if db := database.DB.Find(&creators); db.Error != nil {
					config.Logger.Errorw("failed to query database for content creators",
						"error", db.Error,
					)
					return
				}

				var content = msg.Author.Mention() + " - List of content creators:"
				for _, creator := range creators {
					creatorID := strconv.FormatUint(uint64(creator.ID), 10)
					mention := "<@" + strconv.FormatUint(creator.UserID, 10) + ">"
					content += "\n" + creatorID + ". " + mention + " <https://youtube.com/channel/" + creator.ChannelID + ">"
				}

				if _, err := s.ChannelMessageSendComplex(msg.ChannelID, &discordgo.MessageSend{
					Content:   content,
					Reference: messageRef,
					AllowedMentions: &discordgo.MessageAllowedMentions{
						Users: []string{msg.Author.ID},
					},
				}); err != nil {
					config.Logger.Errorw("failed to send message",
						"error", err,
					)
				}
			}
		}
	}})

	handlers = append(handlers, handler{f: func(s *discordgo.Session, _ *discordgo.Ready) {
		if _, err := scheduler.Cron("*/5 * * * *").Do(func() {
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
				limiter.HasOrCreateKey("yt-"+creator.ChannelID, 1, time.Hour*12)

				if do, err := ytService.PlaylistItems.List([]string{
					"id", "snippet",
				}).PlaylistId(creator.PlaylistID).MaxResults(5).Do(); err != nil {
					config.Logger.Errorw("got error while querying playlist items",
						"channelID", creator.ChannelID,
						"playlistID", creator.PlaylistID,
						"error", err,
					)
				} else {
					for _, video := range do.Items {
						if videoTime, err := time.Parse(time.RFC3339, video.Snippet.PublishedAt); err != nil {
							config.Logger.Errorw("failed to parse video publishedAt time",
								"channelID", creator.ChannelID,
								"playlistID", creator.PlaylistID,
								"videoID", video.Snippet.ResourceId.VideoId,
								"publishedAt", video.Snippet.PublishedAt,
								"error", err,
							)
						} else if videoTime.After(lastCheck) {
							for _, keyword := range config.Config.Bot.Creators.SearchCriteria {
								if strings.Contains(strings.ToLower(video.Snippet.Title), keyword) ||
									strings.Contains(strings.ToLower(video.Snippet.Description), keyword) {
									config.Logger.Infow("found new content creator video",
										"channel", video.Snippet.ChannelTitle,
										"title", video.Snippet.Title,
										"publishedAt", video.Snippet.PublishedAt,
									)

									if allow, _ := limiter.ShouldAllow("yt-"+creator.ChannelID, 1); !allow {
										config.Logger.Infow("video hit the rate limit",
											"channel", video.Snippet.ChannelTitle,
											"title", video.Snippet.Title,
											"publishedAt", video.Snippet.PublishedAt,
										)
									} else {
										for _, channelID := range config.Config.Bot.Creators.AnnounceChannels {
											link := "https://youtu.be/" + video.Snippet.ResourceId.VideoId
											msg := "New video from ``" + video.Snippet.ChannelTitle + "`` " + link
											if _, err := session.ChannelMessageSend(channelID, msg); err != nil {
												config.Logger.Errorw("failed to send message",
													"error", err,
												)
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

			lastCheck = time.Now()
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
}
