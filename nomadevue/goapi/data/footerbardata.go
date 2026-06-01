package data

type FooterBarConfig struct {
	Text       string
	ButtonText string
	ButtonURL  string
	Active     bool
}

func GetFooterBarData() FooterBarConfig {
	return FooterBarConfig{
		Text:       "🌎 Join a community of remote workers living around the world",
		ButtonText: "Join Nomads.com",
		ButtonURL:  "https://nomads.com",
		Active:     true,
	}
}
