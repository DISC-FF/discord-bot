package services

import (
	"github.com/Narasimha1997/ratelimiter"
	"github.com/go-co-op/gocron"
	"time"
)

var (
	globalScheduler   = gocron.NewScheduler(time.UTC)
	globalRateLimiter = ratelimiter.NewAttributeBasedLimiter(false)
)

func StartServices() {
	globalScheduler.StartAsync()
	go creatorsCache.Start()
}

func StopServices() {
	globalScheduler.Stop()
	creatorsCache.Stop()
}
