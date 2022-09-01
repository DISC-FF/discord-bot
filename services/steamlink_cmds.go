package services

import (
	"errors"
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/DISC-FF/discord-bot/utils"
	"github.com/bwmarrin/discordgo"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"strconv"
	"time"
)

func init() {
	discord.RegisterCommand(&discord.Command{
		Command: &discordgo.ApplicationCommand{
			Name:        "link",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Link your steam account",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "code",
					Description: "Link Secret Code",
					Type:        discordgo.ApplicationCommandOptionString,
					Required:    false,
					MinLength:   &codeLength,
					MaxLength:   codeLength,
				},
			},
		},
		Handler: func(session *discordgo.Session, i *discordgo.InteractionCreate) {
			user := utils.GetUserFromInteraction(i.Interaction)

			iUserID, _ := strconv.ParseUint(user.ID, 10, 64)
			discordUser, err := getOrCreateDiscordUser(iUserID)
			if err != nil {
				config.Logger.Errorw("could not get or create discord user",
					"error", err,
				)
				return
			}

			if discordUser.SteamID != nil {
				if err := discord.Respond(i.Interaction, "You already have a linked steam account."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
			}

			if len(i.ApplicationCommandData().Options) > 0 {
				code := i.ApplicationCommandData().Options[0].StringValue()

				var linkRequest database.LinkRequest
				if result := database.DB.First(&linkRequest, "steam_user_id IS NOT NULL AND code = ? AND expires_at > ?", code, time.Now()); result.Error != nil {
					if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
						config.Logger.Errorw("failed to query database for link request",
							"error", result.Error,
						)
						return
					}

					if err := discord.Respond(i.Interaction, "Request code invalid or expired."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
					return
				}

				if err := database.DB.Transaction(func(tx *gorm.DB) error {
					if result := tx.Model(discordUser).Update("steam_id", linkRequest.SteamUserID); result.Error != nil {
						return result.Error
					}

					if result := tx.Create(&database.DiscordUserLog{
						UserID: discordUser.ID,
						Type:   database.LogSteamLinked,
						Data: datatypes.JSON(
							fmt.Sprintf(`{"steam_id": %d}`, *linkRequest.SteamUserID),
						),
					}); result.Error != nil {
						return result.Error
					}
					return nil
				}); err != nil {
					config.Logger.Errorw("failed to link user steam account",
						"error", err,
					)
					return
				}

				if err := discord.Respond(i.Interaction, "Your steam account has been successfully linked."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
			}

			var linkRequest database.LinkRequest
			if result := database.DB.First(&linkRequest, "discord_user_id = ? AND expires_at > ?", user.ID, time.Now()); result.Error != nil {
				if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
					config.Logger.Errorw("failed to query database for link request",
						"error", result.Error,
					)
					return
				}

				userID, _ := strconv.ParseUint(user.ID, 10, 64)
				linkRequest.DiscordUserID = &userID
				linkRequest.Code = generateCode()
				linkRequest.ExpiresAt = time.Now().Add(3 * time.Minute)

				if result := database.DB.Create(&linkRequest); result.Error != nil {
					config.Logger.Errorw("failed to create link request",
						"error", result.Error,
					)
					return
				}
			}

			if err := discord.Respond(i.Interaction, fmt.Sprintf("To link your steam account, enter any server and type ``!link %s``.", linkRequest.Code)); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		},
	})

	discord.RegisterCommand(&discord.Command{
		Command: &discordgo.ApplicationCommand{
			Name:        "unlink",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Unlink your steam account",
		},
		Handler: func(session *discordgo.Session, i *discordgo.InteractionCreate) {
			user := utils.GetUserFromInteraction(i.Interaction)

			iUserID, _ := strconv.ParseUint(user.ID, 10, 64)
			discordUser, err := getOrCreateDiscordUser(iUserID)
			if err != nil {
				config.Logger.Errorw("could not get or create discord user",
					"error", err,
				)
				return
			}

			if discordUser.SteamID == nil {
				if err := discord.Respond(i.Interaction, "You don't have a linked steam account."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
			}

			oldSteamID := *discordUser.SteamID
			if err := database.DB.Transaction(func(tx *gorm.DB) error {
				if result := tx.Model(discordUser).Update("steam_id", nil); result.Error != nil {
					return result.Error
				}

				if result := tx.Create(&database.DiscordUserLog{
					UserID: discordUser.ID,
					Type:   database.LogSteamUnlinked,
					Data: datatypes.JSON(
						fmt.Sprintf(`{"steam_id": %d}`, oldSteamID),
					),
				}); result.Error != nil {
					return result.Error
				}
				return nil
			}); err != nil {
				config.Logger.Errorw("failed to unlink user steam account",
					"error", err,
				)
				return
			}

			if err := discord.Respond(i.Interaction, "Your steam account has been unlinked."); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		},
	})
}
