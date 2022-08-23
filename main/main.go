package main

import (
	"github.com/DISC-FF/discord-bot"
	"github.com/DISC-FF/discord-bot/api"
	"github.com/DISC-FF/discord-bot/config"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	discffbot.StartBot()
	defer discffbot.ShutdownBot()

	api.StartApi()
	defer api.ShutdownApi()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, os.Interrupt)
	sig := <-shutdownSignal

	config.Logger.Debugw("received shutdown signal",
		"signal", sig,
	)
}
