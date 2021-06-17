package main

import (
	"os"
	"os/signal"
	"syscall"
)

func main() {
	setUpConfig()
	setUpLogger()

	setUpBot()
	setUpYoutube()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, os.Interrupt)
	sig := <-shutdownSignal

	logger.Debugw("received shutdown signal",
		"signal", sig,
	)
	closeYoutube()
	closeBot()
}
