package cmd

import (
	"exia/global"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
)

func RunService() {
	runService(StartHTTPServer)
}

// FIX: signal should be referred to systemctl manual
func runService(startUpFn func() (exitFn func(), err error)) error {
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	exitFn, err := startUpFn()
	if err != nil {
		return err
	}
EXIT:
	for {
		sig := <-sc
		global.LOG.Info("fetch signal", zap.String("signal", sig.String()))

		switch sig {
		case syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT:
			break EXIT
		case syscall.SIGHUP:
		default:
			break EXIT
		}
	}
	exitFn()
	global.LOG.Info("Server shutdown...")
	os.Exit(0)
	return nil
}
