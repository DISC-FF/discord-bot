package api

import (
	"context"
	"github.com/DISC-FF/discord-bot/config"
	"net"
	"net/http"
	"time"
)

var srv *http.Server

func StartApi() {
	srv = &http.Server{
		Addr: "0.0.0.0:27020",

		// Good practice to set timeouts to avoid Slowloris attacks.
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
		IdleTimeout:  time.Second * 30,

		// Pass our instance of gorilla/mux in.
		Handler: router,
	}

	go func() {
		listener, err := net.Listen("tcp", srv.Addr)
		if err != nil {
			config.Logger.Fatalw("error starting api listener",
				"error", err,
			)
		}
		config.Logger.Infof("api server listening on %s", srv.Addr)

		_ = srv.Serve(listener)
	}()
}

func ShutdownApi() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		config.Logger.Errorw("failed to shutdown api server",
			"error", err,
		)
	}
}
