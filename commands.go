package discffbot

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
	"regexp"
)

type command struct {
	guilds  []string
	command *discordgo.ApplicationCommand
	handler func(s *discordgo.Session, i *discordgo.InteractionCreate)
}

var (
	commands = []*command{
		{
			command: &discordgo.ApplicationCommand{
				Name:        "button",
				Type:        discordgo.ChatApplicationCommand,
				Description: "Press the button if you dare",
			},
			handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Are you comfortable with buttons?",
						Flags:   1 << 6,
						Components: []discordgo.MessageComponent{
							discordgo.ActionsRow{
								Components: []discordgo.MessageComponent{
									discordgo.Button{
										Label: "Press Me!",
										Style: discordgo.LinkButton,
										URL:   "https://youtu.be/K7XHy8nppf4",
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
		},
	}
	components      = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){}
	regexComponents = map[*regexp.Regexp]func(s *discordgo.Session, i *discordgo.InteractionCreate, match []string){}
)

func init() {
	handlers = append(handlers, handler{f: func(s *discordgo.Session, _ *discordgo.Ready) {
		// Per guild application commands
		for _, guild := range s.State.Guilds {
			if guildCmds, err := s.ApplicationCommands(config.Config.Bot.AppID, guild.ID); err == nil {
				for _, guildCmd := range guildCmds {
					if cmd := getCommand(guildCmd.Name, guild.ID); cmd == nil {
						if err := s.ApplicationCommandDelete(config.Config.Bot.AppID, guild.ID, guildCmd.ID); err != nil {
							config.Logger.Errorw("failed to delete application command",
								"command", guildCmd.Name,
								"error", err,
							)
						}
					}
				}
			}

			for _, cmd := range commands {
				if len(cmd.guilds) > 0 && strExists(cmd.guilds, guild.ID) {
					if _, err := s.ApplicationCommandCreate(config.Config.Bot.AppID, guild.ID, cmd.command); err != nil {
						config.Logger.Errorw("failed to create application command",
							"command", cmd.command.Name,
							"error", err,
						)
					}
				}
			}
		}

		// Global application commands
		if globalCmds, err := s.ApplicationCommands(config.Config.Bot.AppID, ""); err == nil {
			for _, globalCmd := range globalCmds {
				if cmd := getCommand(globalCmd.Name, ""); cmd == nil || len(cmd.guilds) > 0 {
					if err := s.ApplicationCommandDelete(config.Config.Bot.AppID, "", globalCmd.ID); err != nil {
						config.Logger.Errorw("failed to delete application command",
							"command", globalCmd.Name,
							"error", err,
						)
					}
				}
			}
		}

		for _, cmd := range commands {
			if len(cmd.guilds) == 0 {
				if _, err := s.ApplicationCommandCreate(config.Config.Bot.AppID, "", cmd.command); err != nil {
					config.Logger.Errorw("failed to create application command",
						"command", cmd.command.Name,
						"error", err,
					)
				}
			}
		}
	}})

	handlers = append(handlers, handler{f: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.Type {
		case discordgo.InteractionApplicationCommand, discordgo.InteractionApplicationCommandAutocomplete:
			if cmd := getCommand(i.ApplicationCommandData().Name, i.GuildID); cmd != nil {
				cmd.handler(s, i)
				break
			}
		case discordgo.InteractionMessageComponent:
			customID := i.MessageComponentData().CustomID
			if component, ok := components[customID]; ok {
				component(s, i)
			} else {
				for regex, handler := range regexComponents {
					match := regex.FindStringSubmatch(customID)
					if len(match) > 0 {
						handler(s, i, match)
						break
					}
				}
			}
		case discordgo.InteractionModalSubmit:
			customID := i.ModalSubmitData().CustomID
			if component, ok := components[customID]; ok {
				component(s, i)
			} else {
				for regex, handler := range regexComponents {
					match := regex.FindStringSubmatch(customID)
					if len(match) > 0 {
						handler(s, i, match)
						break
					}
				}
			}
		}
	}})
}

func getCommand(name string, guildID string) *command {
	for _, cmd := range commands {
		if cmd.command.Name == name {
			// If this is a global command no need to check for guildID
			if len(cmd.guilds) == 0 {
				return cmd
			}

			// Check if this command contains the guildID
			if strExists(cmd.guilds, guildID) {
				return cmd
			}
		}
	}
	return nil
}
