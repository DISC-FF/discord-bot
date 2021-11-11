package main

import (
	discffbot "github.com/DISC-FF/discord-bot"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	discffbot.StartBot()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, os.Interrupt)
	sig := <-shutdownSignal

	discffbot.Logger.Debugw("received shutdown signal",
		"signal", sig,
	)
	discffbot.ShutdownBot()
}
