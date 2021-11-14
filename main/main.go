package main

import (
	discffbot "github.com/DISC-FF/discord-bot"
	"github.com/DISC-FF/discord-bot/config"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	discffbot.StartBot()
	defer discffbot.ShutdownBot()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, os.Interrupt)
	sig := <-shutdownSignal

	config.Logger.Debugw("received shutdown signal",
		"signal", sig,
	)
}
