package data

type SearchItem struct {
	Emoji string
	Label string
}

type SearchSection struct {
	Type  string
	Items []SearchItem
}

type SearchDropdownResponse struct {
	Sections []SearchSection
}

func GetSearchDropdownData() SearchDropdownResponse {
	return SearchDropdownResponse{
		Sections: []SearchSection{
			{
				Type: "column",
				Items: []SearchItem{
					{Emoji: "🍦", Label: "Cold now"},
					{Emoji: "☀️", Label: "Warm now"},
					{Emoji: "💵", Label: "US$1K/mo"},
					{Emoji: "🛰️", Label: "Fast internet"},
					{Emoji: "🔥", Label: "Popular now"},
					{Emoji: "🥇", Label: "Top ranked"},
					{Emoji: "🍦", Label: "Cold now"},
					{Emoji: "👮", Label: "Safe"},
					{Emoji: "🛰️", Label: "Fast internet"},
					{Emoji: "💨", Label: "Clean air now"},
					{Emoji: "👍", Label: "Liked by members"},
					{Emoji: "🔥", Label: "Popular now"},
					{Emoji: "📈", Label: "Growing in nomads"},
					{Emoji: "🥇", Label: "Top ranked"},
					{Emoji: "💎", Label: "Hidden gem"},
					{Emoji: "✨", Label: "You haven't been"},
				},
			},
			{
				Type: "column",
				Items: []SearchItem{
					{Emoji: "✨", Label: "For you"},
					{Emoji: "🇰🇭", Label: "Near Cambodia"},
					{Emoji: "🇪🇺", Label: "Europe"},
					{Emoji: "⛩️", Label: "Asia"},
					{Emoji: "🇺🇸", Label: "United States"},
					{Emoji: "🇪🇺", Label: "Europe"},
					{Emoji: "🌍", Label: "Africa"},
					{Emoji: "🕌", Label: "Middle East"},
					{Emoji: "⛩️", Label: "Asia"},
					{Emoji: "🏄", Label: "Oceania"},
					{Emoji: "🛰️", Label: "Space"},
					{Emoji: "🇺🇸", Label: "United States"},
					{Emoji: "🌴", Label: "Caribbean"},
					{Emoji: "🇪🇺", Label: "European Union"},
					{Emoji: "🇪🇺", Label: "Not in Schengen"},
					{Emoji: "🤝", Label: "Easy to make friends"},
				},
			},
			{
				Type: "column",
				Items: []SearchItem{
					{Emoji: "❤️", Label: "Great for dating"},
					{Emoji: "♻️", Label: "All year round"},
					{Emoji: "📅", Label: "Jan"},
					{Emoji: "📅", Label: "Feb"},
					{Emoji: "📅", Label: "Mar"},
					{Emoji: "📅", Label: "Jan"},
					{Emoji: "📅", Label: "Feb"},
					{Emoji: "📅", Label: "Mar"},
					{Emoji: "📅", Label: "Apr"},
					{Emoji: "📅", Label: "May"},
					{Emoji: "📅", Label: "Jun"},
					{Emoji: "📅", Label: "Jul"},
					{Emoji: "📅", Label: "Aug"},
					{Emoji: "📅", Label: "Sep"},
					{Emoji: "📅", Label: "Oct"},
					{Emoji: "📅", Label: "Nov"},
					{Emoji: "📅", Label: "Dec"},
				},
			},
		},
	}
}
