package app

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo-contrib/prometheus"
	echo "github.com/labstack/echo/v4"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
)

// App helps to start application in a right way and stop it gracefully
// Additionally app adding some common API's like prometheus exporter
type App struct {
	starters []func(ctx context.Context) error
	stoppers []func(ctx context.Context) error
	ctx      context.Context
	logger   zerolog.Logger
	errs     chan error
}

// New for now app only adding prometheus exporter to the /metrics api
// graceful shutdown and all other common functionality will be moved later on
func New(ctx context.Context, logger zerolog.Logger) *App {
	return &App{
		ctx:    ctx,
		logger: logger.With().Str("service", "app").Logger(),
		errs:   make(chan error),
	}
}

// WithHTTP adding http server to the app. Server should be initialised outside of app
// WithHTTP just registering http Echo in the app and run it when Run method will be called
func (app *App) WithHTTP(e *echo.Echo, addr string) *App {
	e.HideBanner = true
	return app.
		WithStart(func(ctx context.Context) error {
			logger := app.logger.With().Ctx(ctx).Logger()
			logger.Info().Msgf("starting server on %v", addr)
			err := e.Start(addr)
			if err != nil {
				return errors.Wrap(err, "start http")
			}

			return nil
		}).
		WithStop(func(ctx context.Context) error {
			logger := app.logger.With().Ctx(ctx).Logger()
			logger.Info().Msg("stopping http server...")
			err := e.Shutdown(ctx)
			if err != nil {
				return errors.Wrap(err, "http server shutdown")
			}
			logger.Info().Msg("http server successfully stopped")
			return nil
		})
}

// WithPromEcho adding prometheus exporter to the http server. Server should be initialised outside of app
func (app *App) WithPromEcho(e *echo.Echo) *App {
	prom := prometheus.NewPrometheus("echo", nil)
	prom.Use(e)

	return app
}

// WithStart adding custom starter to the app. Starter just registering and run when Run method will be called
// If your starter starting some service which required to stop you can add service stopper via WithStop method
func (app *App) WithStart(starter func(ctx context.Context) error) *App {
	app.starters = append(app.starters, starter)
	return app
}

// WithStop adding custom stopper to the app. Stopper just registering and call when App will stop execution
// because of signal or some errors
func (app *App) WithStop(stopper func(ctx context.Context) error) *App {
	app.stoppers = append(app.stoppers, stopper)
	return app
}

// WithGRPC adding grpc server to the app. Server should be initialised outside of app
// WithGRPC just registering grpc in the app and run when Run method will be called
func (app *App) WithGRPC(server *grpc.Server, addr string) *App {
	return app.
		WithStart(func(ctx context.Context) error {
			logger := app.logger.With().Ctx(ctx).Logger()
			logger.Info().Msg("initialising grpc server...")
			listener, err := net.Listen("tcp", addr)
			if err != nil {
				return errors.Wrapf(err, "listen tcp: %v", addr)
			}
			logger.Info().Msgf("starting grpc server on %s", addr)
			err = server.Serve(listener)
			if err != nil {
				return errors.Wrap(err, "run grpc")
			}

			return nil
		}).
		WithStop(func(ctx context.Context) error {
			logger := app.logger.With().Ctx(ctx).Logger()
			logger.Info().Msg("stopping grpc server...")
			server.GracefulStop()
			logger.Info().Msg("grpc server successfully stopped")
			return nil
		})
}

// Run asynchronously calling each starter registered in the app and block execution until signal will be received
// or error on context occurred. At the end calling each stopper
func (app *App) Run() error {
	ctx, cancel := context.WithCancel(app.ctx)
	defer cancel()

	app.ctx = ctx

	for _, startFunc := range app.starters {
		go func(startFunc func(ctx context.Context) error) {
			if err := startFunc(app.ctx); err != nil {
				app.errs <- err
			}
		}(startFunc)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	logger := app.logger.With().Ctx(app.ctx).Logger()
	select {
	case <-quit:
		logger.Info().Msg("sigterm or sigint received. Stopping app...")
		cancel()
		return app.stop()
	case <-app.ctx.Done():
		logger.Info().Msg("app context was cancelled. Stopping app...")
		return app.stop()
	case err := <-app.errs:
		logger.Error().Err(err).Msg("error occurred on app initialisation")
		return err
	}
}

func (app *App) stop() error {
	logger := app.logger.With().Ctx(app.ctx).Logger()
	for _, stopFunc := range app.stoppers {
		if err := stopFunc(app.ctx); err != nil {
			return err
		}
	}
	logger.Info().Msg("service stopped")
	logger.Info().Msg("goodbye")
	return nil
}
