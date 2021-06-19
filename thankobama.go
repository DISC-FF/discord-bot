package main

import (
	"github.com/bwmarrin/discordgo"
	"time"
)

func init() {
	handlers = append(handlers, func(s *discordgo.Session, _ *discordgo.Ready) {
		go func() {
			ticker := time.NewTicker(12 * time.Hour)
			for range ticker.C {
				if channel, err := s.UserChannelCreate("363803980800983044"); err != nil {
					logger.Errorw("failed to get obama user channel",
						"error", err,
					)
				} else if _, err := s.ChannelMessageSend(channel.ID, "Thanks Obama"); err != nil {
					logger.Errorw("failed to thank obama",
						"error", err,
					)
				}
			}
		}()
	})
}
