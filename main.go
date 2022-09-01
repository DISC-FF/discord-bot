package main

import (
	"github.com/DISC-FF/discord-bot/api"
	"github.com/DISC-FF/discord-bot/config"
	"github.com/DISC-FF/discord-bot/discord"
	"github.com/DISC-FF/discord-bot/services"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	discord.StartBot()
	defer discord.ShutdownBot()

	api.StartApi()
	defer api.ShutdownApi()

	services.StartServices()
	defer services.StopServices()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, os.Interrupt)
	sig := <-shutdownSignal

	config.Logger.Debugw("received shutdown signal",
		"signal", sig,
	)
}
