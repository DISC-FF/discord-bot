package discffbot

import (
	"errors"
	"fmt"
	"github.com/DISC-FF/discord-bot/api"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/bwmarrin/discordgo"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

var (
	codeLength = 8
	codePool   = "abcdefghijklmnopqrstuvwxyzABCEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	ErrInternalServerError = errors.New("internal server error")
	ErrMissingSteamIDField = errors.New("missing form steamID field")
	ErrMissingCodeField    = errors.New("missing form code field")
	ErrSteamAlreadyLinked  = errors.New("steam account already linked")
	ErrNoLinkedDiscord     = errors.New("user does not have a linked discord account")
	ErrMemberNotInGuild    = errors.New("could not find guild member")
	ErrInvalidRequestCode  = errors.New("invalid request code or expired")
)

type steamLinkUser struct {
	Username  string   `json:"username"`
	DiscordID string   `json:"discord_id"`
	SteamID   string   `json:"steam_id"`
	Ranks     []string `json:"ranks"`
}

func init() {
	handlers = append(handlers, handler{f: func(s *discordgo.Session, _ *discordgo.Ready) {
		var linkedUsers []database.LinkedUser
		if result := database.DB.Find(&linkedUsers); result.Error != nil {
			config.Logger.Errorw("failed to query database for linked users",
				"error", result.Error,
			)
			return
		}

		for _, linkedUser := range linkedUsers {
			userID := strconv.FormatUint(linkedUser.DiscordUserID, 10)
			if member, err := session.GuildMember(config.Config.SteamLink.GuildID, userID); err == nil {
				_ = s.State.MemberAdd(member)
			}
		}
	}, once: true})

	api.HandleAuthJSON(config.Config.SteamLink.Token, "/link/create", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := r.ParseForm(); err != nil {
			config.Logger.Errorw("failed to parse request form",
				"error", err,
			)
			return nil, ErrInternalServerError
		}

		config.Logger.Debugw("request /link/create", "form", r.PostForm)

		steamID := r.PostForm.Get("steamID")
		if steamID == "" {
			return nil, ErrMissingSteamIDField
		}

		var linkedUser database.LinkedUser
		if result := database.DB.First(&linkedUser, "steam_user_id = ?", steamID); result.Error != nil {
			if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				config.Logger.Errorw("failed to query database for linked user",
					"error", result.Error,
				)
				return nil, ErrInternalServerError
			}
		} else {
			return nil, ErrSteamAlreadyLinked
		}

		var linkRequest database.LinkRequest
		if result := database.DB.First(&linkRequest, "steam_user_id = ? AND expires_at > ?", steamID, time.Now()); result.Error != nil {
			if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				config.Logger.Errorw("failed to query database for link request",
					"error", result.Error,
				)
				return nil, ErrInternalServerError
			}

			uSteamID, _ := strconv.ParseUint(steamID, 10, 64)
			linkRequest.SteamUserID = &uSteamID
			linkRequest.Code = generateCode()
			linkRequest.ExpiresAt = time.Now().Add(3 * time.Minute)

			if result := database.DB.Create(&linkRequest); result.Error != nil {
				config.Logger.Errorw("failed to create link request",
					"error", result.Error,
				)
				return nil, ErrInternalServerError
			}
		}

		return map[string]any{"code": linkRequest.Code}, nil
	}).Methods("POST")

	api.HandleAuthJSON(config.Config.SteamLink.Token, "/link/confirm", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := r.ParseForm(); err != nil {
			config.Logger.Errorw("failed to parse request form",
				"error", err,
			)
			return nil, ErrInternalServerError
		}

		config.Logger.Debugw("request /link/confirm", "form", r.PostForm)

		steamID := r.PostForm.Get("steamID")
		if steamID == "" {
			return nil, ErrMissingSteamIDField
		}

		code := r.PostForm.Get("code")
		if code == "" {
			return nil, ErrMissingCodeField
		}

		var linkRequest database.LinkRequest
		if result := database.DB.First(&linkRequest, "discord_user_id IS NOT NULL AND code = ? AND expires_at > ?", code, time.Now()); result.Error != nil {
			if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				config.Logger.Errorw("failed to query database for link request",
					"error", result.Error,
				)
				return nil, ErrInternalServerError
			}
			return nil, ErrInvalidRequestCode
		}

		userID := strconv.FormatUint(*linkRequest.DiscordUserID, 10)
		member, err := session.State.Member(config.Config.SteamLink.GuildID, userID)
		if err != nil {
			if member, err = session.GuildMember(config.Config.SteamLink.GuildID, userID); err != nil {
				return nil, ErrMemberNotInGuild
			}
			_ = session.State.MemberAdd(member)
		}

		var linkedUser database.LinkedUser

		uSteamID, _ := strconv.ParseUint(steamID, 10, 64)
		linkedUser.DiscordUserID = *linkRequest.DiscordUserID
		linkedUser.SteamUserID = uSteamID

		if result := database.DB.Create(&linkedUser); result.Error != nil {
			config.Logger.Errorw("failed to create linked user",
				"error", result.Error,
			)
			return nil, ErrInternalServerError
		}

		var ranks = make([]string, 0)
		for _, role := range member.Roles {
			if rank := findKey(config.Config.SteamLink.Ranks, role); rank != nil {
				ranks = append(ranks, *rank)
			}
		}

		return steamLinkUser{
			Username:  member.User.Username,
			DiscordID: strconv.FormatUint(linkedUser.DiscordUserID, 10),
			SteamID:   strconv.FormatUint(linkedUser.SteamUserID, 10),
			Ranks:     ranks,
		}, nil
	}).Methods("POST")

	api.HandleAuthJSON(config.Config.SteamLink.Token, "/link/remove", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := r.ParseForm(); err != nil {
			config.Logger.Errorw("failed to parse request form",
				"error", err,
			)
			return nil, ErrInternalServerError
		}

		config.Logger.Debugw("request /link/remove", "form", r.PostForm)

		steamID := r.PostForm.Get("steamID")
		if steamID == "" {
			return nil, ErrMissingSteamIDField
		}

		var linkedUser database.LinkedUser
		if result := database.DB.First(&linkedUser, "steam_user_id = ?", steamID); result.Error != nil {
			if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				config.Logger.Errorw("failed to query database for linked user",
					"error", result.Error,
				)
				return nil, ErrInternalServerError
			}
			return nil, ErrNoLinkedDiscord
		}

		userID := strconv.FormatUint(linkedUser.DiscordUserID, 10)
		member, err := session.State.Member(config.Config.SteamLink.GuildID, userID)
		if err != nil {
			if member, err = session.GuildMember(config.Config.SteamLink.GuildID, userID); err != nil {
				return nil, ErrMemberNotInGuild
			}
			_ = session.State.MemberAdd(member)
		}

		if result := database.DB.Delete(&linkedUser); result.Error != nil {
			config.Logger.Errorw("failed to delete linked user",
				"error", result.Error,
			)
			return nil, ErrInternalServerError
		}

		var ranks = make([]string, 0)
		for _, role := range member.Roles {
			if rank := findKey(config.Config.SteamLink.Ranks, role); rank != nil {
				ranks = append(ranks, *rank)
			}
		}

		return steamLinkUser{
			Username:  member.User.Username,
			DiscordID: strconv.FormatUint(linkedUser.DiscordUserID, 10),
			SteamID:   strconv.FormatUint(linkedUser.SteamUserID, 10),
			Ranks:     ranks,
		}, nil
	}).Methods("POST")

	api.HandleJSON("/users/latest", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := r.ParseForm(); err != nil {
			config.Logger.Errorw("failed to parse request form",
				"error", err,
			)
			return nil, ErrInternalServerError
		}

		config.Logger.Debugw("request /users/latest", "form", r.Form)

		var after = time.Now().Add(-10 * time.Minute)
		if r.Form.Has("after") {
			if parsed, err := strconv.ParseInt(r.Form.Get("after"), 10, 64); err == nil {
				after = time.Unix(parsed, 0)
			}
		}

		var linkedUsers []database.LinkedUser
		if result := database.DB.Find(&linkedUsers, "created_at >= ?", after); result.Error != nil {
			config.Logger.Errorw("failed to query database for linked users",
				"error", result.Error,
			)
			return nil, ErrInternalServerError
		}

		var users = make([]steamLinkUser, 0)

		for _, linkedUser := range linkedUsers {
			userID := strconv.FormatUint(linkedUser.DiscordUserID, 10)
			member, err := session.State.Member(config.Config.SteamLink.GuildID, userID)
			if err != nil {
				if member, err = session.GuildMember(config.Config.SteamLink.GuildID, userID); err != nil {
					continue
				}
				_ = session.State.MemberAdd(member)
			}

			var ranks = make([]string, 0)
			for _, role := range member.Roles {
				if rank := find(config.Config.SteamLink.Ranks, role); rank != nil {
					ranks = append(ranks, *rank)
				}
			}

			users = append(users, steamLinkUser{
				Username:  member.User.Username,
				DiscordID: strconv.FormatUint(linkedUser.DiscordUserID, 10),
				SteamID:   strconv.FormatUint(linkedUser.SteamUserID, 10),
				Ranks:     ranks,
			})
		}

		return users, nil
	}).Methods("GET")

	api.HandleJSON("/users/steam/{steamID:[0-9]{17}}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		vars := mux.Vars(r)

		config.Logger.Debugf("request /users/steam/%s", vars["steamID"])

		var linkedUser database.LinkedUser
		if result := database.DB.First(&linkedUser, "steam_user_id = ?", vars["steamID"]); result.Error != nil {
			if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				config.Logger.Errorw("failed to query database for linked user",
					"error", result.Error,
				)
				return nil, ErrInternalServerError
			}
			return nil, ErrNoLinkedDiscord
		}

		userID := strconv.FormatUint(linkedUser.DiscordUserID, 10)
		member, err := session.State.Member(config.Config.SteamLink.GuildID, userID)
		if err != nil {
			if member, err = session.GuildMember(config.Config.SteamLink.GuildID, userID); err != nil {
				return nil, ErrMemberNotInGuild
			}
			_ = session.State.MemberAdd(member)
		}

		var ranks = make([]string, 0)
		for _, role := range member.Roles {
			if rank := findKey(config.Config.SteamLink.Ranks, role); rank != nil {
				ranks = append(ranks, *rank)
			}
		}

		return steamLinkUser{
			Username:  member.User.Username,
			DiscordID: strconv.FormatUint(linkedUser.DiscordUserID, 10),
			SteamID:   strconv.FormatUint(linkedUser.SteamUserID, 10),
			Ranks:     ranks,
		}, nil
	}).Methods("GET")

	commands = append(commands, &command{
		command: &discordgo.ApplicationCommand{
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
		handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			user := getUserFromInteraction(i.Interaction)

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

					if err := interactionRespond(i.Interaction, "Request code invalid or expired."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
					return
				}

				var linkedUser database.LinkedUser

				uUserID, _ := strconv.ParseUint(user.ID, 10, 64)
				linkedUser.DiscordUserID = uUserID
				linkedUser.SteamUserID = *linkRequest.SteamUserID

				if result := database.DB.Create(&linkedUser); result.Error != nil {
					config.Logger.Errorw("failed to create linked user",
						"error", result.Error,
					)
					return
				}

				if err := interactionRespond(i.Interaction, "Your steam account has been successfully linked."); err != nil {
					config.Logger.Errorw("failed to respond to interaction",
						"error", err,
					)
				}
				return
			}

			var linkedUser database.LinkedUser
			if result := database.DB.First(&linkedUser, "discord_user_id = ?", user.ID); result.Error != nil {
				if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
					config.Logger.Errorw("failed to query database for linked user",
						"error", result.Error,
					)
					return
				}
			} else {
				if err := interactionRespond(i.Interaction, "You already have a linked steam account."); err != nil {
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

			if err := interactionRespond(i.Interaction, fmt.Sprintf("To link your steam account, enter any server and type ``!link %s``.", linkRequest.Code)); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		},
	})

	commands = append(commands, &command{
		command: &discordgo.ApplicationCommand{
			Name:        "unlink",
			Type:        discordgo.ChatApplicationCommand,
			Description: "Unlink your steam account",
		},
		handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			user := getUserFromInteraction(i.Interaction)

			var linkedUser database.LinkedUser
			if result := database.DB.First(&linkedUser, "discord_user_id = ?", user.ID); result.Error != nil {
				if errors.Is(result.Error, gorm.ErrRecordNotFound) {
					if err := interactionRespond(i.Interaction, "You don't have a linked steam account."); err != nil {
						config.Logger.Errorw("failed to respond to interaction",
							"error", err,
						)
					}
					return
				}

				config.Logger.Errorw("failed to query database for linked user",
					"error", result.Error,
				)
				return
			}

			if result := database.DB.Delete(&linkedUser); result.Error != nil {
				config.Logger.Errorw("failed to delete linked user",
					"error", result.Error,
				)
				return
			}

			if err := interactionRespond(i.Interaction, "Your steam account has been unlinked."); err != nil {
				config.Logger.Errorw("failed to respond to interaction",
					"error", err,
				)
			}
		},
	})
}

func generateCode() string {
	rand.Seed(time.Now().UnixNano())

	bytes := make([]byte, codeLength)
	for i := 0; i < codeLength; i++ {
		bytes[i] = codePool[rand.Intn(len(codePool))]
	}
	return string(bytes)
}
