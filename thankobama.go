package main

import (
	"github.com/bwmarrin/discordgo"
)

func init() {
	var running = false
	handlers = append(handlers, func(s *discordgo.Session, _ *discordgo.Ready) {
		if !running {
			if _, err := scheduler.Cron("0 */12 * * *").WaitForSchedule().Do(func() {
				if channel, err := s.UserChannelCreate("363803980800983044"); err != nil { // iDesolate
					logger.Errorw("failed to get obama user channel",
						"error", err,
					)
				} else if _, err := s.ChannelMessageSend(channel.ID, "Thanks Obama"); err != nil {
					logger.Errorw("failed to thank obama",
						"error", err,
					)
				}
			}); err != nil {
				logger.Errorw("failed to create thanks obama job",
					"error", err,
				)
			}

			running = true
		}
	})
}
