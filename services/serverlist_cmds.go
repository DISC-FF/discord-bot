package services

import (
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/bwmarrin/discordgo"
	"strings"
)

func init() {
	discord.RegisterCommand(&discord.Command{
		Command: &discordgo.ApplicationCommand{
			Name:        "servers",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Get a list of DISC-FF servers",
		},
		Handler: func(session *discordgo.Session, i *discordgo.InteractionCreate) {
			var options []discordgo.SelectMenuOption
			for _, server := range config.Config.Servers {
				if serverInfo, _, err := getServerQueryCache(server); err == nil {
					serverName := strings.Trim(serverInfo.Name, "\u0001")

					var description string
					if state, _ := serversCache.Get(fmt.Sprintf(CacheServerStateKey, server)); state == ServerStateOnline {
						description = fmt.Sprintf("Players: %d/%d | IP: %s", serverInfo.Players, serverInfo.MaxPlayers, server)
					} else {
						description = fmt.Sprintf("Offline | IP: %s", server)
					}

					options = append(options, discordgo.SelectMenuOption{
						Value:       server.IP,
						Label:       serverName,
						Description: description,
						Emoji: discordgo.ComponentEmoji{
							ID: "912455677362974720",
						},
					})
				} else {
					config.Logger.Errorw("failed to get server info cache",
						"server", server,
						"error", err,
					)
				}
			}

			if len(options) == 0 {
				if err := discord.Respond(i.Interaction, "Oops, something gone wrong.\nHol' up, you aren't supposed to see this message."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
			}

			if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Select a server for more information:",
					Flags:   discordgo.MessageFlagsEphemeral,
					Components: []discordgo.MessageComponent{
						discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								discordgo.SelectMenu{
									CustomID:    "select_server_info",
									Placeholder: "Select one of the servers 👇",
									Options:     options,
								},
							},
						},
					},
				},
			}); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		},
	})

	discord.RegisterComponent("select_server_info", func(session *discordgo.Session, i *discordgo.InteractionCreate) {
		serverIP := i.MessageComponentData().Values[0]
		server := getServerByIP(serverIP)
		if server == nil {
			config.Logger.Errorw("failed to get server from component data",
				"serverIP", serverIP,
			)
			return
		}

		if serverInfo, playerInfo, err := getServerQueryCache(server); err == nil {
			var playerNames []string
			for _, player := range playerInfo.Players {
				playerName := strings.TrimSpace(player.Name)
				if playerName != "" {
					playerNames = append(playerNames, playerName)
				}
			}
			if len(playerNames) == 0 {
				playerNames = append(playerNames, "--------")
			}

			if err := discord.RespondWithEmbed(i.Interaction, &discordgo.MessageEmbed{
				Color: 0x9d5321,
				Author: &discordgo.MessageEmbedAuthor{
					Name:    strings.Trim(serverInfo.Name, "\u0001"),
					IconURL: "https://wiki.teamfortress.com/w/images/4/41/Team_Fortress_2.png",
				},
				Fields: []*discordgo.MessageEmbedField{
					{
						Name:   fmt.Sprintf("Players [%d/%d]", serverInfo.Players, serverInfo.MaxPlayers),
						Value:  strings.Join(playerNames, ", "),
						Inline: false,
					},
					{
						Name:   "Map",
						Value:  serverInfo.Map,
						Inline: true,
					},
					{
						Name:   "Join Game",
						Value:  "steam://connect/" + server.IP,
						Inline: true,
					},
				},
				Footer: &discordgo.MessageEmbedFooter{
					Text: fmt.Sprintf("%s - %s", server.Name, server.IP),
				},
			}); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		}
	})
}
