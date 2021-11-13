package config

import (
	"fmt"
	"github.com/knadh/koanf"
	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
)

type (
	config struct {
		Debug    bool
		Bot      bot
		Database database
		Logger   logger
	}

	bot struct {
		Token         string
		AppID         string
		Admins        []string
		EmojiChannels []string
		Creators      creators
	}

	creators struct {
		YouTubeApiKey    string
		AnnounceChannels []string
		SearchCriteria   []string
	}

	database struct {
		Dsn string
	}

	logger struct {
		Enabled    bool
		Filename   string
		MaxSize    int
		MaxAge     int
		MaxBackups int
		LocalTime  bool
		Compress   bool
	}
)

var k = koanf.New(".")
var Config config

func init() {
	if err := k.Load(structs.Provider(config{}, "koanf"), nil); err != nil {
		panic(fmt.Errorf("error loading default config: %w", err))
	}

	if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
		panic(fmt.Errorf("error loading config: %w", err))
	}

	if err := k.Unmarshal("", &Config); err != nil {
		panic(fmt.Errorf("error unmarshaling config: %w", err))
	}
}
