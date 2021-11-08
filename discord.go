package discffbot

import (
	"github.com/DISC-FF/discord-bot/config"
	"github.com/Narasimha1997/ratelimiter"
	"github.com/bwmarrin/discordgo"
	"github.com/go-co-op/gocron"
	"time"
)

var Scheduler = gocron.NewScheduler(time.UTC)
var limiter = ratelimiter.NewAttributeBasedLimiter(true)

var session *discordgo.Session
var handlers []interface{}

func SetUpBot() {
	discordgo.Logger = func(msgL, caller int, format string, a ...interface{}) {
		switch msgL {
		case discordgo.LogError:
			Logger.Errorf(format, a)
		case discordgo.LogWarning:
			Logger.Warnf(format, a)
		case discordgo.LogInformational:
			Logger.Infof(format, a)
		case discordgo.LogDebug:
			Logger.Debugf(format, a)
		}
	}

	var err error
	if session, err = discordgo.New("Bot " + config.Config.Bot.Token); err != nil {
		Logger.Fatalw("failed to create bot session",
			"error", err,
		)
	}

	session.AddHandler(func(s *discordgo.Session, msg *discordgo.MessageCreate) {
		if err := s.UpdateStatusComplex(discordgo.UpdateStatusData{
			Status: "dnd",
			Activities: []*discordgo.Activity{{
				Name: "you sleeping (・－・)",
				Type: 3, // Watching
			}},
		}); err != nil {
			Logger.Errorw("failed to update bot status",
				"error", err,
			)
		}
	})

	for _, handler := range handlers {
		session.AddHandler(handler)
	}

	if err := session.Open(); err != nil {
		Logger.Fatalw("failed to open bot connection",
			"error", err,
		)
	}

	Logger.Info("bot is now running")
}

func CloseBot() {
	if err := session.Close(); err != nil {
		Logger.Fatalw("failed to close bot session",
			"error", err,
		)
	}
}

func isAdmin(userID string) bool {
	for _, a := range config.Config.Bot.Admins {
		if a == userID {
			return true
		}
	}
	return false
}
