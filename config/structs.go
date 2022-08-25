package config

type (
	config struct {
		Debug         bool
		Database      string
		Bot           Bot
		Ranking       Ranking
		SteamLink     SteamLink
		EmojiChannels []string
		Creators      Creators
		Servers       []*Server
		Suggestions   map[string]Suggestions
		Giveaways     map[string]Giveaways
		Logger        logger
	}

	Bot struct {
		Token  string
		AppID  string
		Admins Mentions
	}

	Ranking struct {
		GuildID  string
		Levels   map[int]string
		Channels []string
	}

	SteamLink struct {
		GuildID string
		Token   string
		Ranks   map[string]string
	}

	Creators struct {
		YouTubeApiKey  string
		SearchCriteria []string
		GuildChannels  map[string][]string
	}

	Server struct {
		Name string
		IP   string
		Link string
	}

	Suggestions struct {
		PostChannelID   string
		LogChannelID    string
		Admins          Mentions
		VoteReactions   []Emote
		StatusReactions map[int]Emote
	}

	Giveaways struct {
		ChannelID string
	}

	Mentions struct {
		Users []string
		Roles []string
	}

	Emote struct {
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

func (server Server) String() string {
	return server.Name
}
