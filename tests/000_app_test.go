package tests

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"backend/app"
	config2 "backend/internal/infra/config"
	logger2 "backend/internal/infra/logger"
)

func TestValidateApp(t *testing.T) {
	config := &config2.Config{}
	logger := &logger2.Logger{}
	t.Run("control app", func(t *testing.T) {
		err := fx.ValidateApp(fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
			defer func(Zap *zap.Logger) {
				err := Zap.Sync()
				if err != nil {
					println(err)
				}
			}(logger.Zap)

			return &fxevent.ZapLogger{Logger: logger.Zap}
		}),
			fx.Supply(logger.Zap, logger, config),
			app.ControlApp)
		require.NoError(t, err)
	})
	t.Run("decide app", func(t *testing.T) {
		err := fx.ValidateApp(fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
			defer func(Zap *zap.Logger) {
				err := Zap.Sync()
				if err != nil {
					println(err)
				}
			}(logger.Zap)

			return &fxevent.ZapLogger{Logger: logger.Zap}
		}),
			fx.Supply(logger.Zap, logger, config),
			app.DecideApp)
		require.NoError(t, err)
	})

	t.Run("event app", func(t *testing.T) {
		err := fx.ValidateApp(fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
			defer func(Zap *zap.Logger) {
				err := Zap.Sync()
				if err != nil {
					println(err)
				}
			}(logger.Zap)

			return &fxevent.ZapLogger{Logger: logger.Zap}
		}),
			fx.Supply(logger.Zap, logger, config),
			app.EventApp)
		require.NoError(t, err)
	})
	t.Run("notif app", func(t *testing.T) {
		err := fx.ValidateApp(fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
			defer func(Zap *zap.Logger) {
				err := Zap.Sync()
				if err != nil {
					println(err)
				}
			}(logger.Zap)

			return &fxevent.ZapLogger{Logger: logger.Zap}
		}),
			fx.Supply(logger.Zap, logger, config),
			app.NotifApp)
		require.NoError(t, err)
	})
}
