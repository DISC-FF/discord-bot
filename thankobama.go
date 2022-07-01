package discffbot

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
)

func init() {
	handlers = append(handlers, handler{f: func(s *discordgo.Session, _ *discordgo.Ready) {
		if _, err := scheduler.Cron("0 */12 * * *").WaitForSchedule().Do(func() {
			if channel, err := s.UserChannelCreate("363803980800983044"); err != nil { // iDesolate
				config.Logger.Errorw("failed to get obama user channel",
					"error", err,
				)
			} else if _, err := s.ChannelMessageSend(channel.ID, "Thanks Obama"); err != nil {
				config.Logger.Errorw("failed to thank obama",
					"error", err,
				)
			}
		}); err != nil {
			config.Logger.Errorw("failed to create thanks obama job",
				"error", err,
			)
		}
	}, once: true})
}
