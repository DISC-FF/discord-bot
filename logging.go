package discffbot

import (
	"github.com/DISC-FF/discord-bot/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"os"
)

var Logger *zap.SugaredLogger

func init() {
	var zapConfig = zap.NewProductionEncoderConfig()
	var level = zap.InfoLevel
	if config.Config.Debug {
		level = zap.DebugLevel
	}

	zapConfig.ConsoleSeparator = "\u0020"
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("02 Jan 15:04")
	zapConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	consoleEncoder := zapcore.NewConsoleEncoder(zapConfig)

	var core zapcore.Core
	if config.Config.Logger.Enabled {
		zapConfig.EncodeTime = zapcore.EpochNanosTimeEncoder
		zapConfig.EncodeLevel = zapcore.LowercaseLevelEncoder
		fileEncoder := zapcore.NewJSONEncoder(zapConfig)

		core = zapcore.NewTee(
			zapcore.NewCore(fileEncoder, zapcore.AddSync(&lumberjack.Logger{
				Filename:   config.Config.Logger.Filename,
				MaxSize:    config.Config.Logger.MaxSize,
				MaxAge:     config.Config.Logger.MaxAge,
				MaxBackups: config.Config.Logger.MaxBackups,
				LocalTime:  config.Config.Logger.LocalTime,
				Compress:   config.Config.Logger.Compress,
			}), level),
			zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stderr), level),
		)
	} else {
		core = zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stderr), level)
	}

	Logger = zap.New(core).Sugar()
}
