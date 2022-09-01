package services

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/DISC-FF/discord-bot/utils"
	"github.com/bwmarrin/discordgo"
	"regexp"
)

var emojiPattern = regexp.MustCompile("^(?:(?:<a?:\\w*:\\d{18}>|[^\\x00-\\x7F])\\s{0,5}){1,10}$")

func init() {
	discord.AddEventHandler(func(s *discordgo.Session, msg *discordgo.MessageCreate) {
		if msg.Author != nil && msg.Author.ID == s.State.User.ID {
			return
		}

		if utils.Contains(config.Config.EmojiChannels, msg.ChannelID) && !isAllowedEmojiMsg(msg.Message) {
			if err := s.ChannelMessageDelete(msg.ChannelID, msg.ID); err != nil {
				config.Logger.Errorw("failed to delete message",
					"error", err,
				)
			}
		}
	})

	discord.AddEventHandler(func(s *discordgo.Session, msg *discordgo.MessageUpdate) {
		if msg.Author != nil && msg.Author.ID == s.State.User.ID {
			return
		}

		if utils.Contains(config.Config.EmojiChannels, msg.ChannelID) && !isAllowedEmojiMsg(msg.Message) {
			if err := s.ChannelMessageDelete(msg.ChannelID, msg.ID); err != nil {
				config.Logger.Errorw("failed to delete message",
					"error", err,
				)
			}
		}
	})
}

func isAllowedEmojiMsg(msg *discordgo.Message) bool {
	if msg.Content == "" {
		return len(msg.StickerItems) > 0
	}
	return emojiPattern.MatchString(msg.Content)
}
