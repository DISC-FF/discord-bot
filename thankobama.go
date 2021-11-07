package discffbot

import (
	"github.com/bwmarrin/discordgo"
)

func init() {
	var running = false
	handlers = append(handlers, func(s *discordgo.Session, _ *discordgo.Ready) {
		if !running {
			if _, err := Scheduler.Cron("0 */12 * * *").Do(func() {
				if channel, err := s.UserChannelCreate("363803980800983044"); err != nil { // iDesolate
					Logger.Errorw("failed to get obama user channel",
						"error", err,
					)
				} else if _, err := s.ChannelMessageSend(channel.ID, "Thanks Obama"); err != nil {
					Logger.Errorw("failed to thank obama",
						"error", err,
					)
				}
			}); err != nil {
				Logger.Errorw("failed to create thanks obama job",
					"error", err,
				)
			}

			running = true
		}
	})
}
