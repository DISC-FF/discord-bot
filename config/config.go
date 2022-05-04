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
		Debug         bool
		Database      string
		Bot           bot
		Admins        []string
		Servers       []string
		EmojiChannels []string
		Creators      creators
		Suggestions   map[string]Suggestions
		Logger        logger
	}

	bot struct {
		Token string
		AppID string
	}

	creators struct {
		YouTubeApiKey  string
		SearchCriteria []string
		GuildChannels  map[string][]string
	}

	Suggestions struct {
		PostChannelID   string
		LogChannelID    string
		Admins          mentions
		VoteReactions   []emote
		StatusReactions map[int]emote
	}

	mentions struct {
		Users []string
		Roles []string
	}

	emote struct {
		ID   string
		Name string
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

	provider := file.Provider("config.json")
	if err := k.Load(provider, json.Parser()); err != nil {
		panic(fmt.Errorf("error loading config: %w", err))
	}

	if err := k.Unmarshal("", &Config); err != nil {
		panic(fmt.Errorf("error unmarshalling config: %w", err))
	}

	_ = provider.Watch(func(event interface{}, err error) {
		if err != nil {
			Logger.Errorw("got config file watcher error",
				"error", err,
			)
			return
		}

		Logger.Info("config changed, reloading..")
		if err := k.Load(provider, json.Parser()); err != nil {
			Logger.Errorw("got error while loading config",
				"error", err,
			)
			return
		}

		var c config
		if err := k.Unmarshal("", &c); err != nil {
			Logger.Errorw("got error while unmarshalling config",
				"error", err,
			)
			return
		}
		Config = c
		Logger.Info("config has been reloaded")
	})
}
