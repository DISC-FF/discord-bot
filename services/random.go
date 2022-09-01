package services

import (
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/bwmarrin/discordgo"
	"math/rand"
	"time"
)

func init() {
	var minValue float64 = 0
	var minAmount float64 = 1

	discord.RegisterCommand(&discord.Command{
		Command: &discordgo.ApplicationCommand{
			Name:        "random",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Generate a random set of numbers",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "start",
					Description: "Start number",
					Type:        discordgo.ApplicationCommandOptionInteger,
					Required:    true,
					MinValue:    &minValue,
					MaxValue:    1000000 - 1,
				},
				{
					Name:        "finish",
					Description: "Finish number",
					Type:        discordgo.ApplicationCommandOptionInteger,
					Required:    true,
					MinValue:    &minValue,
					MaxValue:    1000000,
				},
				{
					Name:        "amount",
					Description: "Amount of numbers to generate",
					Type:        discordgo.ApplicationCommandOptionInteger,
					Required:    true,
					MinValue:    &minAmount,
					MaxValue:    200,
				},
				{
					Name:        "allow_repeats",
					Description: "Allow repeats",
					Type:        discordgo.ApplicationCommandOptionBoolean,
					Required:    true,
				},
			},
		},
		Handler: func(_ *discordgo.Session, i *discordgo.InteractionCreate) {
			options := i.ApplicationCommandData().Options
			start := options[0].UintValue()
			finish := options[1].UintValue()
			amount := options[2].UintValue()
			allowRepeats := options[3].BoolValue()

			if start >= finish {
				if err := discord.Respond(i.Interaction, "Oops, something gone wrong.\nStart number must be lower than finish number."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
			}

			if !allowRepeats && amount > (finish-start)+1 {
				if err := discord.Respond(i.Interaction, "Oops, something gone wrong.\nAmount can't be bigger than the possible amount of numbers to generate when allow_repeats is false."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
			}

			var result []uint64
			var possible []uint64
			for i := start; i <= finish; i++ {
				possible = append(possible, i)
			}

			rand.Seed(time.Now().UnixNano())
			if !allowRepeats {
				rand.Shuffle(len(possible), func(i, j int) {
					possible[i], possible[j] = possible[j], possible[i]
				})

				result = possible[:amount]
			} else {
				for uint64(len(result)) < amount {
					randomIndex := rand.Intn(len(possible))
					result = append(result, possible[randomIndex])
				}
			}

			if err := discord.Respond(i.Interaction, fmt.Sprintf("%v", result)); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		},
	})
}
