package cmd

import (
	"context"
	"exia/core/api"
	"exia/core/svc/impl"
	"exia/global"
	"net/http"
	"time"

	"go.uber.org/zap"
)

func StartHTTPServer() (exitFn func(), err error) {
	service := impl.NewService(global.STORE)
	r := api.NewRouter(service)
	srv := &http.Server{
		Addr:         ":8000",
		Handler:      r,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 30,
	}

	go func() {
		var err error
		err = srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			global.LOG.Error("Failed to listen on http server", zap.Error(err))
		}
	}()

	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
		defer cancel()
		srv.SetKeepAlivesEnabled(false)
		if err := srv.Shutdown(ctx); err != nil {
			global.LOG.Error("Failed to shutdown http server", zap.Error(err))
		}
	}, nil
}
