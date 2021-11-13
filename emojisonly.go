package discffbot

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
	"regexp"
)

var emojiPattern = regexp.MustCompile("^(?:(?:<a?:\\w*:\\d{18}>|[^\\x00-\\x7F])\\s{0,5}){1,10}$")

func init() {
	handlers = append(handlers, handler{f: func(s *discordgo.Session, msg *discordgo.MessageCreate) {
		if isEmojiChannel(msg.ChannelID) && !emojiPattern.MatchString(msg.Content) {
			if err := s.ChannelMessageDelete(msg.ChannelID, msg.ID); err != nil {
				config.Logger.Errorw("failed to delete message",
					"error", err,
				)
			}
		}
	}})

	handlers = append(handlers, handler{f: func(s *discordgo.Session, msg *discordgo.MessageUpdate) {
		if isEmojiChannel(msg.ChannelID) && !emojiPattern.MatchString(msg.Content) {
			if err := s.ChannelMessageDelete(msg.ChannelID, msg.ID); err != nil {
				config.Logger.Errorw("failed to delete message",
					"error", err,
				)
			}
		}
	}})
}

func isEmojiChannel(channel string) bool {
	for _, c := range config.Config.Bot.EmojiChannels {
		if c == channel {
			return true
		}
	}
	return false
}
