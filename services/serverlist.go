package services

import (
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/bwmarrin/discordgo"
	"github.com/jellydator/ttlcache/v2"
	"github.com/rumblefrog/go-a2s"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	CacheServerKey      = "sl_%s"
	CacheServerFailsKey = CacheServerKey + "_fails"
	CacheServerStateKey = CacheServerKey + "_state"

	ServerStateOnline  string = "online"
	ServerStateOffline string = "offline"
)

var serversCache = ttlcache.NewCache()

func init() {
	discord.AddEventHandlerOnce(func(session *discordgo.Session, _ *discordgo.Ready) {
		if _, err := globalScheduler.CronWithSeconds("*/30 * * * * *").SingletonMode().StartImmediately().Do(func() {
			var wg sync.WaitGroup
			for _, server := range config.Config.Servers {
				cacheKey := fmt.Sprintf(CacheServerKey, server)
				cacheFailsKey := fmt.Sprintf(CacheServerFailsKey, server)
				cacheStateKey := fmt.Sprintf(CacheServerStateKey, server)

				wg.Add(1)
				go func(server *config.Server) {
					defer wg.Done()

					if serverInfo, playerInfo, err := queryServer(server); err == nil {
						_ = serversCache.Set(cacheKey, []interface{}{serverInfo, playerInfo})

						if state, err := serversCache.Get(fmt.Sprintf(CacheServerStateKey, server)); err == ttlcache.ErrNotFound || state == ServerStateOffline {
							_ = serversCache.Set(cacheStateKey, ServerStateOnline)

							if err != ttlcache.ErrNotFound {
								config.Logger.Infow("server marked as online",
									"server", server,
								)
							}
						}

						_ = serversCache.Remove(cacheFailsKey)
					} else {
						var fails = 1
						if cachedFails, err := serversCache.Get(cacheFailsKey); err == nil {
							fails += cachedFails.(int)
						}

						_ = serversCache.Set(cacheFailsKey, fails)
						if fails == 3 {
							_ = serversCache.Set(cacheStateKey, ServerStateOffline)
							config.Logger.Infow("server marked as offline",
								"server", server,
							)
						}
					}
				}(server)
			}

			wg.Wait()

			var fields []*discordgo.MessageEmbedField

			var totalPlayersCount int
			var maxPlayersCount int
			var totalServers int
			for _, server := range config.Config.Servers {
				if serverInfo, playerInfo, err := getServerQueryCache(server); err == nil {
					serverName := strings.Trim(serverInfo.Name, "\u0001")
					joinGame := fmt.Sprintf("[Join Game](https://disc-ff.com/tf/redirect_to_steam.php?ip=%s)", server.IP)

					if state, _ := serversCache.Get(fmt.Sprintf(CacheServerStateKey, server)); state == ServerStateOnline {
						serverPlayerCount := playerInfo.Count
						serverMaxPlayers := serverInfo.MaxPlayers
						serverMap := serverInfo.Map

						fields = append(fields, &discordgo.MessageEmbedField{
							Name:   "\u200B",
							Value:  fmt.Sprintf("**%s**\n%d/%d - ``%s`` - **%s**", serverName, serverPlayerCount, serverMaxPlayers, serverMap, joinGame),
							Inline: false,
						})

						totalPlayersCount += int(serverPlayerCount)
						maxPlayersCount += int(serverMaxPlayers)
					} else {
						fields = append(fields, &discordgo.MessageEmbedField{
							Name:   "\u200B",
							Value:  fmt.Sprintf("**%s**\nOffline - **%s**", serverName, joinGame),
							Inline: false,
						})
					}

					totalServers++
				}
			}

			fields = append(fields, &discordgo.MessageEmbedField{
				Name:   "\u200B",
				Value:  fmt.Sprintf("**Server Count**: %d\n**Current Players**: %d/%d", totalServers, totalPlayersCount, maxPlayersCount),
				Inline: false,
			})

			var serverLists []database.ServerList
			if db := database.DB.Find(&serverLists); db.Error != nil {
				config.Logger.Errorw("failed to query database for server lists",
					"error", db.Error,
				)
				return
			}

			for _, sl := range serverLists {
				channelID := strconv.FormatUint(sl.ChannelID, 10)
				messageID := strconv.FormatUint(sl.MessageID, 10)

				_, _ = session.ChannelMessageEditEmbed(channelID, messageID, &discordgo.MessageEmbed{
					Color: 0xc33131,
					Author: &discordgo.MessageEmbedAuthor{
						Name:    "DISC-FF Server List",
						IconURL: "https://cdn.discordapp.com/icons/224706012697985025/a_24d5284d77886a56da2d9525915f7bee.webp",
					},
					Fields: fields,
					Footer: &discordgo.MessageEmbedFooter{
						Text: "Last Updated",
					},
					Timestamp: time.Now().Format(time.RFC3339),
				})
			}
		}); err != nil {
			config.Logger.Errorw("failed to create server list update job",
				"error", err,
			)
		}
	})
}

func getServerByIP(ip string) *config.Server {
	for _, server := range config.Config.Servers {
		if server.IP == ip {
			return server
		}
	}
	return nil
}

func getServerQueryCache(server *config.Server) (*a2s.ServerInfo, *a2s.PlayerInfo, error) {
	if cachedValue, err := serversCache.Get(fmt.Sprintf(CacheServerKey, server)); err == nil {
		serverQuery := cachedValue.([]interface{})
		return serverQuery[0].(*a2s.ServerInfo), serverQuery[1].(*a2s.PlayerInfo), nil
	} else {
		return nil, nil, err
	}
}

func queryServer(server *config.Server) (*a2s.ServerInfo, *a2s.PlayerInfo, error) {
	client, err := a2s.NewClient(server.IP, a2s.TimeoutOption(time.Second))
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
