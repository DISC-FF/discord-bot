package discffbot

import (
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
	"github.com/jellydator/ttlcache/v2"
	"github.com/rumblefrog/go-a2s"
	"strings"
	"time"
)

func init() {
	handlers = append(handlers, handler{f: func(s *discordgo.Session, _ *discordgo.Ready) {
		if _, err := scheduler.Cron("* * * * *").SingletonMode().StartImmediately().Do(func() {
			for _, server := range config.Config.Servers {
				cacheKey := "sl_" + server
				cacheFailsKey := cacheKey + "_fails"
				if serverInfo, playerInfo, err := queryServer(server); err == nil {
					_ = cache.Set(cacheKey, []interface{}{serverInfo, playerInfo})
					_ = cache.Remove(cacheFailsKey)
				} else {
					var fails = 0
					if cachedValue, cacheErr := cache.Get(cacheFailsKey); cacheErr == nil {
						fails = cachedValue.(int) + 1
						if fails%3 == 0 {
							config.Logger.Errorw("failed to query server",
								"server", server,
								"fails", fails,
								"error", err,
							)
						}
					}
					_ = cache.Set(cacheFailsKey, fails)
				}
			}
		}); err != nil {
			config.Logger.Errorw("failed to create server list update job",
				"error", err,
			)
		}
	}, once: true})

	commands = append(commands, &command{
		command: &discordgo.ApplicationCommand{
			Name:        "servers",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Get a list of servers",
		},
		handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			var options []discordgo.SelectMenuOption
			for _, server := range config.Config.Servers {
				if serverInfo, _, err := getServerQueryCache(server); err == nil {
					serverName := strings.Trim(serverInfo.Name, "\u0001")
					description := fmt.Sprintf("Offline | IP: %s", server)
					if _, err := cache.Get("sl_" + server + "_fails"); err == ttlcache.ErrNotFound {
						description = fmt.Sprintf("Players: %d/%d | IP: %s", serverInfo.Players, serverInfo.MaxPlayers, server)
					}
					options = append(options, discordgo.SelectMenuOption{
						Value:       server,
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
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Oops, something gone wrong.\nHol' up, you aren't supposed to see this message.",
						Flags:   1 << 6,
					},
				}); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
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
	})

	components["select_server_info"] = func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		server := i.MessageComponentData().Values[0]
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
								Value:  "steam://connect/" + server,
								Inline: true,
							},
						},
						Footer: &discordgo.MessageEmbedFooter{
							Text: server,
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

func getServerQueryCache(server string) (*a2s.ServerInfo, *a2s.PlayerInfo, error) {
	if cachedValue, err := cache.Get("sl_" + server); err == nil {
		serverQuery := cachedValue.([]interface{})
		return serverQuery[0].(*a2s.ServerInfo), serverQuery[1].(*a2s.PlayerInfo), nil
	} else {
		return nil, nil, err
	}
}

func queryServer(server string) (*a2s.ServerInfo, *a2s.PlayerInfo, error) {
	client, err := a2s.NewClient(server, a2s.TimeoutOption(time.Second))
	if err != nil {
		return nil, nil, err
	}
	defer func(client *a2s.Client) {
		if err := client.Close(); err != nil {
			config.Logger.Errorw("error closing a2s client",
				"error", err,
			)
		}
	}(client)

	serverInfo, err := client.QueryInfo()
	if err != nil {
		return nil, nil, err
	}
	playerInfo, err := client.QueryPlayer()
	if err != nil {
		return nil, nil, err
	}

	return serverInfo, playerInfo, err
}
