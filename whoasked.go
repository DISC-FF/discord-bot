package main

import "github.com/bwmarrin/discordgo"

var retards = []string{
	"402645559116169216", // Horizonda SFM
	"462426456090345473", // Toxic
}

func init() {
	handlers = append(handlers, func(s *discordgo.Session, msg *discordgo.MessageCreate) {
		if isFromRetard(msg.Author.ID) {
			if err := s.MessageReactionAdd(msg.ChannelID, msg.ID, ":whoasked:863162822220578867"); err != nil {
				logger.Errorw("failed to notify retard",
					"error", err,
				)
			}
		}
	})
}

func isFromRetard(author string) bool {
	for _, retard := range retards {
		if retard == author {
			return true
		}
	}
	return false
}
