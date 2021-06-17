package main

import (
	"fmt"
	"github.com/knadh/koanf"
	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
)

type (
	Config struct {
		Debug  bool
		Bot    Bot
		Logger Logger
	}

	Bot struct {
		Token           string
		EmojiChannels   []string
		YoutubeChannels []string
		Youtube         Youtube
	}

	Youtube struct {
		ApiKey         string
		Playlists      []string
		SearchCriteria []string
	}

	Logger struct {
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

var config Config

func setUpConfig() {
	if err := k.Load(structs.Provider(Config{}, "koanf"), nil); err != nil {
		panic(fmt.Errorf("error loading default config: %w", err))
	}

	if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
		panic(fmt.Errorf("error loading config: %w", err))
	}

	if err := k.Unmarshal("", &config); err != nil {
		panic(fmt.Errorf("error unmarshaling config: %w", err))
	}
}
