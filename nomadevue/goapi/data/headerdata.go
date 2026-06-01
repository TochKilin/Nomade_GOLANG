package data

type BadgeConfig struct {
	Laurel string
	Title  string
	Stars  string
	Year   string
}

type HeroConfig struct {
	Title    string
	Subtitle string
}

type UserAvatar struct {
	Img string
	Alt string
}

type FeatureItem struct {
	Emoji  string
	Text   string
	Hidden bool
}

type CardConfig struct {
	Thumbnail   string
	BgVideo     string
	Placeholder string
	BtnText     string
	FooterText  string
}

type HeaderResponse struct {
	Badge    BadgeConfig
	Hero     HeroConfig
	Users    []UserAvatar
	MoreUser string
	Features []FeatureItem
	Card     CardConfig
}

func GetHeaderData() HeaderResponse {
	return HeaderResponse{
		Badge: BadgeConfig{
			Laurel: "/laurel.svg",
			Title:  "#1 Nomad Community",
			Stars:  "★ ★ ★ ★ ★",
			Year:   "SINCE 2014",
		},
		Hero: HeroConfig{
			Title:    "🌍 Go nomad",
			Subtitle: "Join a global community of remote workers living and traveling around the world",
		},
		Users: []UserAvatar{
			{Img: "/user_1.webp", Alt: "user"},
			{Img: "/user_2.webp", Alt: "user"},
			{Img: "/user_3.webp", Alt: "user"},
			{Img: "/user_4.webp", Alt: "user"},
			{Img: "/user_5.webp", Alt: "user"},
			{Img: "/user_6.webp", Alt: "user"},
		},
		MoreUser: "+99",
		Features: []FeatureItem{
			{Emoji: "🍹", Text: "Attend 282 meetups/year in 100+ cities", Hidden: false},
			{Emoji: "💖", Text: "Meet new people for dating and friends", Hidden: false},
			{Emoji: "🧪", Text: "Research destinations and find your best place to live and work", Hidden: false},
			{Emoji: "🌎", Text: "Keep track of your travels", Hidden: true},
			{Emoji: "💬", Text: "Join Nomads.com chat", Hidden: true},
		},
		Card: CardConfig{
			Thumbnail:   "/thumbnail.jpg",
			BgVideo:     "/nomad_intro_val1.mp4",
			Placeholder: "Type your email...",
			BtnText:     "Join Nomads.com ›",
			FooterText:  "If you already have an account, we'll log you in",
		},
	}
}
