package services

import (
	"errors"
	"math/rand"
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

func generateCode() string {
	rand.Seed(time.Now().UnixNano())

	bytes := make([]byte, codeLength)
	for i := 0; i < codeLength; i++ {
		bytes[i] = codePool[rand.Intn(len(codePool))]
	}
	return string(bytes)
}
