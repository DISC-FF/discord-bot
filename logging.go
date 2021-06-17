package main

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"os"
)

var logger *zap.SugaredLogger

func setUpLogger() {
	var zapConfig = zap.NewProductionEncoderConfig()
	var level = zap.InfoLevel
	if config.Debug {
		level = zap.DebugLevel
	}

	zapConfig.ConsoleSeparator = "\u0020"
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("02 Jan 15:04")
	zapConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	consoleEncoder := zapcore.NewConsoleEncoder(zapConfig)

	var core zapcore.Core
	if config.Logger.Enabled {
		zapConfig.EncodeTime = zapcore.EpochNanosTimeEncoder
		zapConfig.EncodeLevel = zapcore.LowercaseLevelEncoder
		fileEncoder := zapcore.NewJSONEncoder(zapConfig)

		core = zapcore.NewTee(
			zapcore.NewCore(fileEncoder, zapcore.AddSync(&lumberjack.Logger{
				Filename:   config.Logger.Filename,
				MaxSize:    config.Logger.MaxSize,
				MaxAge:     config.Logger.MaxAge,
				MaxBackups: config.Logger.MaxBackups,
				LocalTime:  config.Logger.LocalTime,
				Compress:   config.Logger.Compress,
			}), level),
			zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stderr), level),
		)
	} else {
		core = zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stderr), level)
	}

	logger = zap.New(core).Sugar()
}
