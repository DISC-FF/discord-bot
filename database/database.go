package database

import (
	"fmt"
	"github.com/DISC-FF/discord-bot/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func init() {
	var err error
	if DB, err = gorm.Open(mysql.Open(config.Config.Database), &gorm.Config{
		Logger: logger.Discard,
	}); err != nil {
		panic(fmt.Errorf("error connecting to database: %w", err))
	}

	if err := DB.AutoMigrate(
		&ContentCreator{}, &ServerList{}, &LinkRequest{}, &LinkedUser{}, &Suggestion{},
	); err != nil {
		panic(fmt.Errorf("error migrating database: %w", err))
	}
}
