package discord

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/bwmarrin/discordgo"
	"github.com/jellydator/ttlcache/v3"
	"strconv"
	"time"
)

var (
	session  *discordgo.Session
	handlers []EventHandler

	usersCache = ttlcache.New[uint64, *discordgo.User](
		ttlcache.WithTTL[uint64, *discordgo.User](3*time.Hour),
		ttlcache.WithDisableTouchOnHit[uint64, *discordgo.User](),
	)
)

func StartBot() {
	discordgo.Logger = func(msgL, caller int, format string, a ...interface{}) {
		switch msgL {
		case discordgo.LogError:
			config.Logger.Errorf(format, a)
		case discordgo.LogWarning:
			config.Logger.Warnf(format, a)
		case discordgo.LogInformational:
			config.Logger.Infof(format, a)
		case discordgo.LogDebug:
			config.Logger.Debugf(format, a)
		}
	}

	var err error
	if session, err = discordgo.New("Bot " + config.Config.Bot.Token); err != nil {
		config.Logger.Fatalw("failed to create bot session",
			"error", err,
		)
	}

	session.AddHandler(func(s *discordgo.Session, _ *discordgo.Ready) {
		if err := s.UpdateStatusComplex(discordgo.UpdateStatusData{
			Status: "dnd",
			Activities: []*discordgo.Activity{{
				Name: "you sleeping (・－・)",
				Type: 3, // Watching
			}},
		}); err != nil {
			config.Logger.Errorw("failed to update bot status",
				"error", err,
			)
		}
	})

	for _, handler := range handlers {
		if handler.RunOnlyOnce() {
			session.AddHandlerOnce(handler.GetFunc())
		} else {
			session.AddHandler(handler.GetFunc())
		}
	}

	go usersCache.Start()
	if err := session.Open(); err != nil {
		config.Logger.Fatalw("failed to open bot connection",
			"error", err,
		)
	}

	config.Logger.Infow("bot is now running", "username", session.State.User.Username)
}

func ShutdownBot() {
	usersCache.Stop()

	if err := session.Close(); err != nil {
		config.Logger.Errorw("failed to close bot session",
			"error", err,
		)
	}
}

func GetSession() *discordgo.Session {
	return session
}

func GetUser(userID uint64) (*discordgo.User, error) {
	if cachedUser := usersCache.Get(userID); cachedUser != nil && !cachedUser.IsExpired() {
		return cachedUser.Value(), nil
	}

	user, err := session.User(strconv.FormatUint(userID, 10))
	if err != nil {
		return nil, err
	}

	usersCache.Set(userID, user, ttlcache.DefaultTTL)
	return user, nil
}

func Respond(i *discordgo.Interaction, message string) error {
	return session.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: message,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func RespondWithEmbed(i *discordgo.Interaction, embed *discordgo.MessageEmbed) error {
	return session.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{embed},
			Flags:  discordgo.MessageFlagsEphemeral,
		},
	})
}
