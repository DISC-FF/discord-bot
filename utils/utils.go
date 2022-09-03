package utils

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
)

func GetUserFromInteraction(i *discordgo.Interaction) *discordgo.User {
	if i.Member != nil {
		return i.Member.User
	}
	return i.User
}

func GetUserFromMessageInteraction(i *discordgo.MessageInteraction) *discordgo.User {
	if i.Member != nil {
		return i.Member.User
	}
	return i.User
}

func GetUserIDFromInteraction(i *discordgo.Interaction) string {
	return GetUserFromInteraction(i).ID
}

func IsUserInMentions(user *discordgo.User, mentions *config.Mentions) bool {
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

func IsInMentions(member *discordgo.Member, mentions *config.Mentions) bool {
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

	return IsUserInMentions(member.User, mentions)
}

func IsBotAdmin(member *discordgo.Member) bool {
	return IsInMentions(member, &config.Config.Bot.Admins)
}

func IsUserBotAdmin(user *discordgo.User) bool {
	return IsUserInMentions(user, &config.Config.Bot.Admins)
}

func IsAdmin(i *discordgo.Interaction, featureAdmins *config.Mentions) bool {
	if i.Member != nil {
		return IsBotAdmin(i.Member) || IsInMentions(i.Member, featureAdmins)
	}
	return IsUserBotAdmin(i.User) || IsUserInMentions(i.User, featureAdmins)
}

func Contains[K comparable](array []K, val K) bool {
	for _, v := range array {
		if v == val {
			return true
		}
	}
	return false
}

func FindKey[K comparable, V any](obj map[K]V, value K) *V {
	for k, v := range obj {
		if k == value {
			return &v
		}
	}
	return nil
}
