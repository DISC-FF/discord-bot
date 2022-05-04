package discffbot

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
)

func getUserIDFromInteraction(i *discordgo.Interaction) string {
	if i.Member != nil {
		return i.Member.User.ID
	}
	return i.User.ID
}

func isGlobalAdmin(userID string) bool {
	for _, a := range config.Config.Admins {
		if a == userID {
			return true
		}
	}
	return false
}

func strExists(array []string, str string) bool {
	for _, v := range array {
		if v == str {
			return true
		}
	}
	return false
}

func creatorsGuilds() []string {
	var guilds []string
	for guild := range config.Config.Creators.GuildChannels {
		guilds = append(guilds, guild)
	}
	return guilds
}

func suggestionsGuilds() []string {
	var guilds []string
	for guild := range config.Config.Suggestions {
		guilds = append(guilds, guild)
	}
	return guilds
}
