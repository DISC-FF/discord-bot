package services

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/bwmarrin/discordgo"
)

func init() {
	discord.AddEventHandlerOnce(func(session *discordgo.Session, _ *discordgo.Ready) {
		if _, err := globalScheduler.Cron("0 */12 * * *").WaitForSchedule().Do(func() {
			if channel, err := session.UserChannelCreate("363803980800983044"); err != nil { // iDesolate
				config.Logger.Errorw("failed to get obama user channel",
					"error", err,
				)
			} else if _, err := session.ChannelMessageSend(channel.ID, "Thanks Obama"); err != nil {
				config.Logger.Errorw("failed to thank obama",
					"error", err,
				)
			}
		}); err != nil {
			config.Logger.Errorw("failed to create thanks obama job",
				"error", err,
			)
		}
	})
}
