package discffbot

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
)

func getUserFromInteraction(i *discordgo.Interaction) *discordgo.User {
	if i.Member != nil {
		return i.Member.User
	}
	return i.User
}

func getUserIDFromInteraction(i *discordgo.Interaction) string {
	return getUserFromInteraction(i).ID
}

func isUserInMentions(user *discordgo.User, mentions *config.Mentions) bool {
	if user == nil || mentions == nil {
		return false
	}

	for _, mentionUser := range mentions.Users {
		if mentionUser == user.ID {
			return true
		}
	}
	return false
}

func isInMentions(member *discordgo.Member, mentions *config.Mentions) bool {
	if member == nil || mentions == nil {
		return false
	}

	for _, memberRole := range member.Roles {
		for _, mentionRole := range mentions.Roles {
			if memberRole == mentionRole {
				return true
			}
		}
	}

	return isUserInMentions(member.User, mentions)
}

func isBotAdmin(member *discordgo.Member) bool {
	return isInMentions(member, &config.Config.Bot.Admins)
}

func isUserBotAdmin(user *discordgo.User) bool {
	return isUserInMentions(user, &config.Config.Bot.Admins)
}

func isAdmin(i *discordgo.Interaction, featureAdmins *config.Mentions) bool {
	if i.Member != nil {
		return isBotAdmin(i.Member) || isInMentions(i.Member, featureAdmins)
	}
	return isUserBotAdmin(i.User) || isUserInMentions(i.User, featureAdmins)
}

func contains[K comparable](array []K, val K) bool {
	for _, v := range array {
		if v == val {
			return true
		}
	}
	return false
}

func findKey[K comparable, V any](obj map[K]V, value K) *V {
	for k, v := range obj {
		if k == value {
			return &v
		}
	}
	return nil
}

func interactionRespond(i *discordgo.Interaction, message string) error {
	return session.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: message,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func interactionRespondEmbed(i *discordgo.Interaction, embed *discordgo.MessageEmbed) error {
	return session.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{embed},
			Flags:  discordgo.MessageFlagsEphemeral,
		},
	})
}

func interactionRespondAutocomplete(i *discordgo.Interaction, choices []*discordgo.ApplicationCommandOptionChoice) error {
	return session.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionApplicationCommandAutocompleteResult,
		Data: &discordgo.InteractionResponseData{
			Choices: choices,
		},
	})
}
