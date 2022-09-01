package discord

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
	"regexp"
	"sync"
)

type Command struct {
	GuildID string
	Command *discordgo.ApplicationCommand
	Handler func(session *discordgo.Session, i *discordgo.InteractionCreate)
}

var (
	commands        []*Command
	components      = map[string]func(session *discordgo.Session, i *discordgo.InteractionCreate){}
	regexComponents = map[*regexp.Regexp]func(session *discordgo.Session, i *discordgo.InteractionCreate, match []string){}

	registered = false
	registerMu sync.RWMutex
)

func init() {
	RegisterCommand(&Command{
		Command: &discordgo.ApplicationCommand{
			Name:        "button",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Press the button if you dare",
		},
		Handler: func(session *discordgo.Session, i *discordgo.InteractionCreate) {
			if err := session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Are you comfortable with buttons?",
					Flags:   discordgo.MessageFlagsEphemeral,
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
	})

	AddEventHandler(func(session *discordgo.Session, _ *discordgo.Ready) {
		registerMu.Lock()
		defer registerMu.Unlock()

		registered = true

		for _, guild := range session.State.Guilds {
			if guildCmds, err := session.ApplicationCommands(config.Config.Bot.AppID, guild.ID); err == nil {
				for _, guildCmd := range guildCmds {
					if cmd := getCommandByName(guildCmd.Name, guild.ID); cmd == nil {
						config.Logger.Debugw("deleting guild command", "name", guildCmd.Name, "guildID", guild.ID)
						if err := session.ApplicationCommandDelete(config.Config.Bot.AppID, guild.ID, guildCmd.ID); err != nil {
							config.Logger.Errorw("failed to delete application command",
								"command", guildCmd.Name,
								"error", err,
							)
						}
					}
				}
			}
		}

		if globalCmds, err := session.ApplicationCommands(config.Config.Bot.AppID, ""); err == nil {
			for _, globalCmd := range globalCmds {
				if cmd := getCommandByName(globalCmd.Name, ""); cmd == nil {
					config.Logger.Debugw("deleting global command", "name", globalCmd.Name)
					if err := session.ApplicationCommandDelete(config.Config.Bot.AppID, "", globalCmd.ID); err != nil {
						config.Logger.Errorw("failed to delete application command",
							"command", globalCmd.Name,
							"error", err,
						)
					}
				}
			}
		}

		for _, cmd := range commands {
			config.Logger.Debugw("creating application command", "name", cmd.Command.Name, "guildID", cmd.GuildID)
			if command, err := session.ApplicationCommandCreate(config.Config.Bot.AppID, cmd.GuildID, cmd.Command); err != nil {
				config.Logger.Errorw("failed to create application command",
					"command", cmd.Command.Name,
					"error", err,
				)
			} else {
				cmd.Command = command
			}
		}
	})

	AddEventHandler(func(session *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.Type {
		case discordgo.InteractionApplicationCommand, discordgo.InteractionApplicationCommandAutocomplete:
			if cmd := getCommandByID(i.ApplicationCommandData().ID); cmd != nil {
				cmd.Handler(session, i)
				break
			}
		case discordgo.InteractionMessageComponent:
			customID := i.MessageComponentData().CustomID
			if component, ok := components[customID]; ok {
				component(session, i)
			} else {
				for regex, handler := range regexComponents {
					match := regex.FindStringSubmatch(customID)
					if len(match) > 0 {
						handler(session, i, match)
						break
					}
				}
			}
		case discordgo.InteractionModalSubmit:
			customID := i.ModalSubmitData().CustomID
			if component, ok := components[customID]; ok {
				component(session, i)
			} else {
				for regex, handler := range regexComponents {
					match := regex.FindStringSubmatch(customID)
					if len(match) > 0 {
						handler(session, i, match)
						break
					}
				}
			}
		}
	})
}

func RegisterCommand(cmd *Command) *Command {
	registerMu.RLock()
	defer registerMu.RUnlock()

	if registered {
		config.Logger.Debugw("creating application command", "name", cmd.Command.Name, "guildID", cmd.GuildID)
		if command, err := session.ApplicationCommandCreate(config.Config.Bot.AppID, cmd.GuildID, cmd.Command); err != nil {
			config.Logger.Errorw("failed to create application command",
				"command", cmd.Command.Name,
				"error", err,
			)
		} else {
			cmd.Command = command
		}
		return cmd
	}

	commands = append(commands, cmd)
	return cmd
}

func RegisterComponent(component string, handler func(session *discordgo.Session, i *discordgo.InteractionCreate)) {
	components[component] = handler
}

func RegisterRegexComponent(regex *regexp.Regexp, handler func(session *discordgo.Session, i *discordgo.InteractionCreate, match []string)) {
	regexComponents[regex] = handler
}

func getCommandByID(id string) *Command {
	for _, cmd := range commands {
		if cmd.Command.ID == id {
			return cmd
		}
	}
	return nil
}

func getCommandByName(name string, guildID string) *Command {
	for _, cmd := range commands {
		if cmd.Command.Name == name {
			if cmd.GuildID == guildID {
				return cmd
			}
		}
	}
	return nil
}
