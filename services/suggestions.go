package services

import (
	"errors"
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
	"strconv"
	"time"
)

func init() {
	discord.AddEventHandler(func(session *discordgo.Session, reaction *discordgo.MessageReactionAdd) {
		if sConfig, ok := config.Config.Suggestions[reaction.GuildID]; ok {
			if reaction.UserID == session.State.User.ID {
				return
			}

			var suggestion database.Suggestion
			if result := database.DB.Where("guild_id = ? AND channel_id = ? AND message_id = ?", reaction.GuildID, reaction.ChannelID, reaction.MessageID).First(&suggestion); result.Error != nil {
				if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
					config.Logger.Errorw("failed to find suggestion",
						"error", result.Error,
					)
				}
				return
			}

			if !isVoteReaction(sConfig, reaction.Emoji) {
				if err := session.MessageReactionRemove(reaction.ChannelID, reaction.MessageID, reaction.Emoji.APIName(), reaction.UserID); err != nil {
					config.Logger.Errorw("failed to remove message reaction",
						"error", err,
					)
				}
			}
		}
	})

	discord.AddEventHandler(func(session *discordgo.Session, msg *discordgo.MessageDelete) {
		if _, ok := config.Config.Suggestions[msg.GuildID]; ok {
			if result := database.DB.Where("guild_id = ? AND channel_id = ? AND message_id = ?", msg.GuildID, msg.ChannelID, msg.ID).Delete(&database.Suggestion{}); result.Error != nil {
				config.Logger.Errorw("failed to soft delete suggestion",
					"error", result.Error,
				)
			}
		}
	})
}

func getSuggestionEmbed(suggestion database.Suggestion) (*discordgo.MessageEmbed, error) {
	user, err := discord.GetSession().User(strconv.FormatUint(suggestion.UserID, 10))
	if err != nil {
		return nil, err
	}

	return &discordgo.MessageEmbed{
		Color: 0x00adee,
		Author: &discordgo.MessageEmbedAuthor{
			Name:    user.String(),
			IconURL: user.AvatarURL(""),
		},
		Title:       suggestion.Title,
		Description: suggestion.Description,
		Footer: &discordgo.MessageEmbedFooter{
			Text: fmt.Sprintf("Suggestion #%d", suggestion.ID),
		},
		Timestamp: suggestion.CreatedAt.Format(time.RFC3339),
	}, nil
}

func isVoteReaction(sConfig config.Suggestions, emoji discordgo.Emoji) bool {
	for _, emote := range sConfig.VoteReactions {
		if emote.ID == emoji.ID {
			return true
		}
	}
	return false
}
