package services

import (
	"context"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/bwmarrin/discordgo"
	"github.com/jellydator/ttlcache/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
	"os"
	"strings"
	"time"
)

var (
	ytService   *youtube.Service
	ytLastCheck time.Time

	creatorsCache = ttlcache.New[string, *youtube.Channel](
		ttlcache.WithTTL[string, *youtube.Channel](1*time.Hour),
		ttlcache.WithDisableTouchOnHit[string, *youtube.Channel](),
	)
)

func init() {
	var err error
	if ytService, err = youtube.NewService(context.Background(), option.WithAPIKey(config.Config.Creators.YouTubeApiKey)); err != nil {
		config.Logger.Fatalw("failed to create youtube service",
			"error", err,
		)
	}

	if b, err := os.ReadFile(".lastcheck"); err == nil {
		if ytLastCheck, err = time.Parse(time.RFC3339, string(b)); err != nil {
			ytLastCheck = time.Now().UTC()
		}
	} else {
		ytLastCheck = time.Now().UTC()
	}

	discord.AddEventHandlerOnce(func(session *discordgo.Session, _ *discordgo.Ready) {
		if _, err := globalScheduler.Cron("*/5 * * * *").SingletonMode().Do(func() {
			config.Logger.Debugw("looking for new content creators videos",
				"lastCheck", ytLastCheck,
			)

			var creators []database.ContentCreator
			if db := database.DB.Find(&creators); db.Error != nil {
				config.Logger.Errorw("failed to query database for content creators",
					"error", db.Error,
				)
				return
			}

			for _, creator := range creators {
				globalRateLimiter.HasOrCreateKey("yt-"+creator.YTChannelID, 1, time.Hour*12)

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
						} else if videoTime.After(ytLastCheck) {
							for _, keyword := range config.Config.Creators.SearchCriteria {
								if strings.Contains(strings.ToLower(video.Snippet.Title), keyword) ||
									strings.Contains(strings.ToLower(video.Snippet.Description), keyword) {
									config.Logger.Infow("found new content creator video",
										"channelID", creator.YTChannelID,
										"id", video.ContentDetails.VideoId,
										"title", video.Snippet.Title,
										"publishedAt", video.ContentDetails.VideoPublishedAt,
									)

									if ok, _ := globalRateLimiter.ShouldAllow("yt-"+creator.YTChannelID, 1); !ok {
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

			ytLastCheck = time.Now().UTC()
			if err := os.WriteFile(".lastcheck", []byte(ytLastCheck.Format(time.RFC3339)), 0o644); err != nil {
				config.Logger.Errorw("failed to write lastCheck file",
					"error", err,
				)
			}
		}); err != nil {
			config.Logger.Errorw("failed to create content creators check job",
				"error", err,
			)
		}
	})
}

func getYTChannel(ytChannelID string) (*youtube.Channel, error) {
	var cacheKey = "yt-" + ytChannelID
	if item := creatorsCache.Get(cacheKey); item != nil && !item.IsExpired() {
		return item.Value(), nil
	}

	if do, err := ytService.Channels.List([]string{
		"id", "snippet", "statistics",
	}).Id(ytChannelID).Do(); err == nil {
		ytChannel := do.Items[0]
		creatorsCache.Set(cacheKey, ytChannel, ttlcache.DefaultTTL)
		return ytChannel, nil
	} else {
		return nil, err
	}
}
