package database

import (
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

var DB *gorm.DB

func init() {
	var err error
	if DB, err = gorm.Open(mysql.Open(config.Config.Database), &gorm.Config{
		PrepareStmt: true,
		Logger:      logger.Discard,
	}); err != nil {
		panic(fmt.Errorf("error connecting to database: %w", err))
	}

	if sqlDB, err := DB.DB(); err == nil {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(10)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
		sqlDB.SetConnMaxIdleTime(30 * time.Minute)
	}

	if err := DB.AutoMigrate(
		&ContentCreator{}, &ServerList{}, &DiscordUser{}, &DiscordUserLog{}, &LinkRequest{}, &Suggestion{},
	); err != nil {
		panic(fmt.Errorf("error migrating database: %w", err))
	}
}
