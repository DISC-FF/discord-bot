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

func simpleInteractionResponse(i *discordgo.Interaction, message string) error {
	return session.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: message,
			Flags:   1 << 6,
		},
	})
}
