package data

type PopupConfig struct {
	Rating       Rating
	Sections     []Section
	Comments     []Comment
	FooterScroll []Comment
	Video        Video
	Members      string
	Button       string
	Footer       string
	FooterBottom string
}

type Rating struct {
	Stars string
	Label string
	Score string
}

type Section struct {
	Title string
	Text1 string
	Img   string
	Text2 string
	Desc  string
}

type Comment struct {
	Img  string
	Name string
	Text string
}

type Video struct {
	Img string
}

func GetPopupData() PopupConfig {
	return PopupConfig{
		Rating: Rating{
			Stars: "⭐⭐⭐⭐⭐",
			Label: "Customer rating",
			Score: "9.0 | 8,329 reviews",
		},
		Sections: []Section{
			{
				Title: "✅ Join a global community",
				Text1: "of remote workers living and traveling around the world",
				Img:   "/join-modal-community.webp",
				Text2: "✅ Get unlimited members-only access to cities in 195+ countries",
				Desc:  "and research the best places to live, travel and work remotely",
			},
			{
				Title: "✅ Access verified data",
				Text1: "of 1,000+ cities around the world",
				Img:   "/join-modal-data.webp",
				Text2: "✅ Real-time cost of living and internet speeds",
				Desc:  "updated daily by our community members",
			},
			{
				Title: "✅ Access verified data",
				Text1: "of 1,000+ cities around the world",
				Img:   "/la.webp",
				Text2: "✅ Real-time cost of living and internet speeds",
				Desc:  "updated daily by our community members",
			},
			{
				Title: "✅ Access verified data",
				Text1: "of 1,000+ cities around the world",
				Img:   "/join-modal-telegram.webp",
				Text2: "✅ Real-time cost of living and internet speeds",
				Desc:  "updated daily by our community members",
			},
			{
				Title: "✅ Access verified data",
				Text1: "of 1,000+ cities around the world",
				Img:   "/cnn.png",
				Text2: "✅ Real-time cost of living and internet speeds",
				Desc:  "updated daily by our community members",
			},
			{
				Title: "✅ Access verified data",
				Text1: "of 1,000+ cities around the world",
				Img:   "/j1.webp",
				Text2: "✅ Real-time cost of living and internet speeds",
				Desc:  "updated daily by our community members",
			},
		},
		Comments: []Comment{
			{Img: "/j1.webp", Name: "@gigigriffis", Text: "I met my boyfriend through this platform."},
		},
		FooterScroll: []Comment{
			{Img: "/p2.webp", Name: "@gigigriffis", Text: "Joining Nomads.com was the best decision I made!"},
			{Img: "/p3.webp", Name: "@alex_nomad", Text: "Met amazing people in Buenos Aires."},
			{Img: "/p4.webp", Name: "@travel_dev", Text: "Life-changing experience for remote work."},
		},
		Video:        Video{Img: "/thumbnail.jpg"},
		Members:      "39,891 members + 543 people joined this month",
		Button:       "Join Nomads.com →",
		Footer:       "By signing up, <strong class='term-g'>terms of service and community guidelines.</strong>",
		FooterBottom: "Nomads.com members work remotely at",
	}
}
