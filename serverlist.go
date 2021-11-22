package discffbot

import (
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
	"github.com/rumblefrog/go-a2s"
	"strings"
	"time"
)

func init() {
	handlers = append(handlers, handler{f: func(s *discordgo.Session, _ *discordgo.Ready) {
		if _, err := scheduler.Cron("* * * * *").Do(func() {
			for _, server := range config.Config.Servers {
				if serverInfo, err := getServerInfo(server); err == nil {
					_ = cache.Set("sl-"+server, serverInfo)
				} else {
					config.Logger.Errorw("failed to query server",
						"server", server,
						"error", err,
					)
				}
			}
		}); err != nil {
			config.Logger.Errorw("failed to create server list update job",
				"error", err,
			)
		}
	}, once: true})

	commands["servers"] = command{
		command: &discordgo.ApplicationCommand{
			Description: "Get a list of servers",
		},
		handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			var options []discordgo.SelectMenuOption
			for _, server := range config.Config.Servers {
				if serverInfo, err := getServerInfoCache(server); err == nil {
					options = append(options, discordgo.SelectMenuOption{
						Value:       server,
						Label:       strings.Trim(serverInfo.Name, "\u0001"),
						Description: "IP: " + server,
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

			if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Select a server for more information:",
					Flags:   1 << 6,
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
	}
	components["select_server_info"] = func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		server := i.MessageComponentData().Values[0]
		if serverInfo, err := getServerInfoCache(server); err == nil {
			if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Flags: 1 << 6,
					Embeds: []*discordgo.MessageEmbed{{
						Color: 0x9d5321,
						Author: &discordgo.MessageEmbedAuthor{
							Name:    strings.Trim(serverInfo.Name, "\u0001"),
							IconURL: "https://wiki.teamfortress.com/w/images/4/41/Team_Fortress_2.png",
						},
						Fields: []*discordgo.MessageEmbedField{
							{
								Name:   "Map",
								Value:  serverInfo.Map,
								Inline: true,
							},
							{
								Name:   "Players",
								Value:  fmt.Sprintf("%d/%d", serverInfo.Players, serverInfo.MaxPlayers),
								Inline: true,
							},
							{
								Name:   "Join Game",
								Value:  "steam://connect/" + server,
								Inline: true,
							},
						},
					}},
				},
			}); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		} else {
			config.Logger.Errorw("failed to get server from cache",
				"server", server,
				"error", err,
			)
		}
	}
}

func getServerInfoCache(server string) (*a2s.ServerInfo, error) {
	if serverInfo, err := cache.Get("sl-" + server); err == nil {
		return serverInfo.(*a2s.ServerInfo), nil
	} else {
		return nil, err
	}
}

func getServerInfo(server string) (*a2s.ServerInfo, error) {
	client, err := a2s.NewClient(server, a2s.TimeoutOption(time.Second))
	if err != nil {
		return nil, err
	}
	defer func(client *a2s.Client) {
		err := client.Close()
		if err != nil {
			config.Logger.Errorw("error closing a2s client",
				"error", err,
			)
		}
	}(client)
	return client.QueryInfo()
}
