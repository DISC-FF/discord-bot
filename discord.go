package main

import (
	"github.com/bwmarrin/discordgo"
	"math/rand"
	"time"
)

var botClose = make(chan struct{})
var session *discordgo.Session
var handlers []interface{}

func setUpBot() {
	discordgo.Logger = func(msgL, caller int, format string, a ...interface{}) {
		switch msgL {
		case discordgo.LogError:
			logger.Errorf(format, a)
		case discordgo.LogWarning:
			logger.Warnf(format, a)
		case discordgo.LogInformational:
			logger.Infof(format, a)
		case discordgo.LogDebug:
			logger.Debugf(format, a)
		}
	}

	var err error
	if session, err = discordgo.New("Bot " + config.Bot.Token); err != nil {
		logger.Fatalw("failed to create bot session",
			"error", err,
		)
	}

	handlers = append(handlers, func(s *discordgo.Session, _ *discordgo.Ready) {
		setRandomStatus()
		go func() {
			ticker := time.NewTicker(30 * time.Minute)
			for {
				select {
				case <-ticker.C:
					setRandomStatus()
				case <-botClose:
					ticker.Stop()
					return
				}
			}
		}()
	})
	for _, handler := range handlers {
		session.AddHandler(handler)
	}

	if err := session.Open(); err != nil {
		logger.Fatalw("failed to open bot connection",
			"error", err,
		)
	}

	logger.Info("bot is now running")
}

func closeBot() {
	close(botClose)
	if err := session.Close(); err != nil {
		logger.Fatalw("failed to close bot session",
			"error", err,
		)
	}
}

var status = []string{
	"for cuties :3", "you sleeping (・－・)",
}

func setRandomStatus() {
	rand.Seed(time.Now().UnixNano())
	if err := session.UpdateStatusComplex(discordgo.UpdateStatusData{
		Status: "dnd",
		Activities: []*discordgo.Activity{{
			Name: status[rand.Intn(len(status)-1)],
			Type: 3, // Watching
		}},
	}); err != nil {
		logger.Errorw("failed to update bot status",
			"error", err,
		)
	}
}
