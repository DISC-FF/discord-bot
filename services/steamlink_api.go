package services

import (
	"errors"
	"fmt"
	"github.com/DISC-FF/discord-bot/api"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/database"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/DISC-FF/discord-bot/utils"
	"github.com/gorilla/mux"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"time"
)

func init() {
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

		var discordUser database.DiscordUser
		if result := database.DB.First(&discordUser, "steam_id = ?", steamID); result.Error != nil {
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
		member, err := discord.GetSession().GuildMember(config.Config.SteamLink.GuildID, userID)
		if err != nil {
			return nil, ErrMemberNotInGuild
		}

		discordUser, err := getOrCreateDiscordUser(*linkRequest.DiscordUserID)
		if err != nil {
			config.Logger.Errorw("could not get or create discord user",
				"error", err,
			)
			return nil, ErrInternalServerError
		}

		iSteamID, _ := strconv.ParseUint(steamID, 10, 64)
		if err := database.DB.Transaction(func(tx *gorm.DB) error {
			if result := tx.Model(discordUser).Update("steam_id", iSteamID); result.Error != nil {
				return result.Error
			}

			if result := tx.Create(&database.DiscordUserLog{
				UserID: discordUser.ID,
				Type:   database.LogSteamLinked,
				Data: datatypes.JSON(
					fmt.Sprintf(`{"steam_id": %d}`, iSteamID),
				),
			}); result.Error != nil {
				return result.Error
			}
			return nil
		}); err != nil {
			config.Logger.Errorw("failed to link user steam account",
				"error", err,
			)
			return nil, ErrInternalServerError
		}

		var ranks = make([]string, 0)
		for _, role := range member.Roles {
			if rank := utils.FindKey(config.Config.SteamLink.Ranks, role); rank != nil {
				ranks = append(ranks, *rank)
			}
		}

		return steamLinkUser{
			Username:  member.User.Username,
			DiscordID: strconv.FormatUint(discordUser.UserID, 10),
			SteamID:   strconv.FormatUint(*discordUser.SteamID, 10),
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

		var discordUser database.DiscordUser
		if result := database.DB.First(&discordUser, "steam_id = ?", steamID); result.Error != nil {
			if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				config.Logger.Errorw("failed to query database for discord user",
					"error", result.Error,
				)
				return nil, ErrInternalServerError
			}
			return nil, ErrNoLinkedDiscord
		}

		userID := strconv.FormatUint(discordUser.UserID, 10)
		member, err := discord.GetSession().GuildMember(config.Config.SteamLink.GuildID, userID)
		if err != nil {
			return nil, ErrMemberNotInGuild
		}

		oldSteamID := *discordUser.SteamID
		if err := database.DB.Transaction(func(tx *gorm.DB) error {
			if result := tx.Model(&discordUser).Update("steam_id", nil); result.Error != nil {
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
			return nil, ErrInternalServerError
		}

		var ranks = make([]string, 0)
		for _, role := range member.Roles {
			if rank := utils.FindKey(config.Config.SteamLink.Ranks, role); rank != nil {
				ranks = append(ranks, *rank)
			}
		}

		return steamLinkUser{
			Username:  member.User.Username,
			DiscordID: strconv.FormatUint(discordUser.UserID, 10),
			SteamID:   strconv.FormatUint(*discordUser.SteamID, 10),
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

		var logTypes = []database.LogType{
			database.LogSteamLinked,
			database.LogSteamUnlinked,
		}
		var latestLogs []struct {
			database.DiscordUserLog

			SteamID *uint64
		}
		if result := database.DB.Model(&database.DiscordUserLog{}).Select(
			"discord_user_logs.id, discord_user_logs.type, discord_user_logs.created_at, du.user_id, du.steam_id",
		).Joins(
			"join discord_users du on discord_user_logs.user_id = du.id",
		).Find(&latestLogs, "type in ? and discord_user_logs.created_at >= ?", logTypes, after); result.Error != nil {
			config.Logger.Errorw("failed to query database for linked users",
				"error", result.Error,
			)
			return nil, ErrInternalServerError
		}

		var users = make([]steamLinkUser, 0)
		/*for _, linkedUser := range linkedUsers {
			userID := strconv.FormatUint(linkedUser.UserID, 10)
			member, err := session.State.Member(config.Config.SteamLink.GuildID, userID)
			if err != nil {
				if member, err = session.GuildMember(config.Config.SteamLink.GuildID, userID); err != nil {
					continue
				}
				_ = session.State.MemberAdd(member)
			}

			var ranks = make([]string, 0)
			for _, role := range member.Roles {
				if rank := findKey(config.Config.SteamLink.Ranks, role); rank != nil {
					ranks = append(ranks, *rank)
				}
			}

			users = append(users, steamLinkUser{
				Username:  member.User.Username,
				DiscordID: strconv.FormatUint(linkedUser.UserID, 10),
				SteamID:   strconv.FormatUint(*linkedUser.SteamID, 10),
				Ranks:     ranks,
			})
		}*/

		return users, nil
	}).Methods("GET")

	api.HandleJSON("/users/steam/{steamID:[0-9]{17}}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		vars := mux.Vars(r)

		config.Logger.Debugf("request /users/steam/%s", vars["steamID"])

		var discordUser database.DiscordUser
		if result := database.DB.First(&discordUser, "steam_id = ?", vars["steamID"]); result.Error != nil {
			if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				config.Logger.Errorw("failed to query database for linked user",
					"error", result.Error,
				)
				return nil, ErrInternalServerError
			}
			return nil, ErrNoLinkedDiscord
		}

		userID := strconv.FormatUint(discordUser.UserID, 10)
		member, err := discord.GetSession().GuildMember(config.Config.SteamLink.GuildID, userID)
		if err != nil {
			return nil, ErrMemberNotInGuild
		}

		var ranks = make([]string, 0)
		for _, role := range member.Roles {
			if rank := utils.FindKey(config.Config.SteamLink.Ranks, role); rank != nil {
				ranks = append(ranks, *rank)
			}
		}

		return steamLinkUser{
			Username:  member.User.Username,
			DiscordID: strconv.FormatUint(discordUser.UserID, 10),
			SteamID:   strconv.FormatUint(*discordUser.SteamID, 10),
			Ranks:     ranks,
		}, nil
	}).Methods("GET")
}
