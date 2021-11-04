package main

import (
	"github.com/Narasimha1997/ratelimiter"
	"github.com/go-co-op/gocron"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var scheduler = gocron.NewScheduler(time.UTC)
var limiter = ratelimiter.NewAttributeBasedLimiter(true)

func main() {
	setUpConfig()
	setUpLogger()

	setUpBot()
	setUpYoutube()

	scheduler.StartAsync()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, os.Interrupt)
	sig := <-shutdownSignal

	logger.Debugw("received shutdown signal",
		"signal", sig,
	)
	scheduler.Stop()
	closeBot()
}
