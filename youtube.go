package main

import (
	"context"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
	"os"
	"strings"
	"time"
)

var lastCheck time.Time

func init() {
	if bytes, err := os.ReadFile(".lastcheck"); err == nil {
		if lastCheck, err = time.Parse(time.RFC3339, string(bytes)); err != nil {
			lastCheck = time.Now()
		}
	} else {
		lastCheck = time.Now()
	}
}

func setUpYoutube() {
	service, err := youtube.NewService(context.Background(), option.WithAPIKey(config.Bot.Youtube.ApiKey))
	if err != nil {
		logger.Fatalw("failed to create youtube service",
			"error", err,
		)
	}

	if _, err := scheduler.Cron("*/5 * * * *").Do(func() {
		logger.Debugw("looking for new content creators videos",
			"lastCheck", lastCheck,
		)

		for _, playlist := range config.Bot.Youtube.Playlists {
			limiter.HasOrCreateKey("yt-"+playlist, 1, time.Hour*12)

			if do, err := service.PlaylistItems.List([]string{
				"contentDetails", "id", "snippet", "status",
			}).PlaylistId(playlist).MaxResults(5).Do(); err != nil {
				logger.Errorw("got error while querying playlist items",
					"playlist", playlist,
					"error", err,
				)
			} else {
				for _, video := range do.Items {
					if videoTime, err := time.Parse(time.RFC3339, video.Snippet.PublishedAt); err != nil {
						logger.Errorw("failed to parse video publishedAt time",
							"playlist", playlist,
							"video", video.Snippet.ResourceId.VideoId,
							"publishedAt", video.Snippet.PublishedAt,
							"error", err,
						)
					} else if videoTime.After(lastCheck) {
						for _, keyword := range config.Bot.Youtube.SearchCriteria {
							if strings.Contains(strings.ToLower(video.Snippet.Title), keyword) ||
								strings.Contains(strings.ToLower(video.Snippet.Description), keyword) {
								logger.Infow("found new content creator video",
									"channel", video.Snippet.ChannelTitle,
									"title", video.Snippet.Title,
									"date", video.Snippet.PublishedAt,
								)

								if allow, _ := limiter.ShouldAllow(playlist, 1); !allow {
									logger.Infow("video hit the rate limit",
										"channel", video.Snippet.ChannelTitle,
										"title", video.Snippet.Title,
										"date", video.Snippet.PublishedAt,
									)
								} else {
									for _, channel := range config.Bot.YoutubeChannels {
										link := "https://youtu.be/" + video.Snippet.ResourceId.VideoId
										msg := "New video from ``" + video.Snippet.ChannelTitle + "`` " + link
										if _, err := session.ChannelMessageSend(channel, msg); err != nil {
											logger.Errorw("failed to send message",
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
		if err := os.WriteFile(".lastcheck", []byte(lastCheck.Format(time.RFC3339)), 0644); err != nil {
			logger.Errorw("failed to write lastCheck file",
				"error", err,
			)
		}
	}); err != nil {
		logger.Errorw("failed to create youtube check job",
			"error", err,
		)
	}
}
