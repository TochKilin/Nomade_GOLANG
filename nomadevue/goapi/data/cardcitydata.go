package data

type Stat struct {
	Label string
	Color string
	Width string
}

type HoverCard struct {
	Img     string
	Name    string
	Text    string
	Privacy string
}

type Profile struct {
	Img       string
	HoverCard *HoverCard
}

type MeetupItem struct {
	Img  string
	Date string
	Rsvp int
}

type Card struct {
	Type     string
	Popular  bool
	Rank     int
	Mbps     int
	City     string
	Country  string
	Weather  string
	Temp     int
	Feel     int
	FeelIcon string
	FeelHot  bool
	Aqi      int
	Price    string
	Img      string
	Stats    []Stat
	AdImg    string
	AdTitle  string
	AdBtn    string
	Title    string
	Items    []MeetupItem
	Profiles []Profile
	Views    int
}

type CardCityData struct {
	Cards []Card `json:"cards"`
}

func GetcardcityData() CardCityData {
	return CardCityData{
		Cards: []Card{
			{Type: "city", Popular: true, Rank: 1, Mbps: 2, City: "Ulobatu", Country: "Indonesia", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "😷", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-1",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "red", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-2",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-6",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 2, Mbps: 6, City: "Seaoul", Country: "South Korea", Weather: "☁️", Temp: 22, Feel: 35, FeelIcon: "🌬️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-3",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-4",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-5",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-2",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-5",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "DaNang", Country: "Vietnam", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-6",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "ad", AdImg: "/left-box.avif", AdTitle: "Global travel and health coverage for nomads, starting at $2/day", AdBtn: "Get insured"},
			{Type: "city", Rank: 3, Mbps: 9, City: "Tokyo", Country: "Japan", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-7",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "red", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Kuala Lumpur", Country: "Malaysia", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-8",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-9",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-10",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-11",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-10",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-12",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-13",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 2, Price: "$2,733", Img: "img-21",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-47",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-6",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-7",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "BAriloche", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-34",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Lishbon", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-35",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Navah Okinawa", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-48",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Sao Paulo", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-36",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Portymao", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-21",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Portto", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-35",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Hong Kong", Country: "Brazil", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-38",
				Stats: []Stat{{Label: "⭐ Overall", Color: "red", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "Ammain", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-2",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "Jaipur", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-39",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "Sydney", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-43",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "Bacelona", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-6",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-44",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "Valencia", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-38",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "Timmisoara", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-40",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "Kula Lumpur", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-41",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "Cap Town", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-42",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "ULwatu Bali", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-3",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-45",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 8, Mbps: 8, City: "Captown", Country: "South Africa", Weather: "🌧️", Temp: 22, Feel: 35, FeelIcon: "🌡️", FeelHot: false, Aqi: 23, Price: "$2,733", Img: "img-46",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Hong Kong", Country: "Hong Kong", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-8",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "red", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "meetup", Title: "🚌 Next meetup (18/mo)", Items: []MeetupItem{
				{Img: "/barcelona-spain.webp", Date: "Fri 6th Mar: Berlin", Rsvp: 1},
				{Img: "/berlin-germany.webp", Date: "Thu 5th Mar: Asuncion", Rsvp: 1},
				{Img: "/asuncion-paraguay.webp", Date: "Sun 1st Mar: Barcelona", Rsvp: 1},
				{Img: "/asuncion-paraguay.webp", Date: "Sun 1st Mar: Barcelona", Rsvp: 1},
				{Img: "/asuncion-paraguay.webp", Date: "Sun 1st Mar: Barcelona", Rsvp: 1},
				{Img: "/austin-tx-united-states.webp", Date: "Sun 1st Mar: Barcelona", Rsvp: 1},
			}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Naha Okinawa", Country: "Japan", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-9",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Dallas Tx", Country: "United States", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-10",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "traveling", Title: "✈️ Traveling Now (23)", Profiles: []Profile{
				{Img: "/p1.webp"}, {Img: "/p2.webp"}, {Img: "/p3.webp"},
				{Img: "/p4.webp"}, {Img: "/p5.webp"}, {Img: "/p6.webp"},
				{Img: "/p8.webp"}, {Img: "/p9.webp"}, {Img: "/p10.webp"},
				{Img: "/p11.webp"}, {Img: "/p12.webp"}, {Img: "/p13.webp"},
				{Img: "/p14.webp"}, {Img: "/p17.webp"}, {Img: "/p16.webp"},
				{Img: "/p17.webp"}, {Img: "/p17.webp"}, {Img: "/p16.webp"},
				{Img: "/p17.webp"},
			}},
			{Type: "city", Rank: 3, Mbps: 9, City: "Amman", Country: "Jordan", Weather: "☀️", Temp: 22, Feel: 35, FeelIcon: "🥵", FeelHot: true, Aqi: 23, Price: "$2,733", Img: "img-11",
				Stats: []Stat{{Label: "⭐ Overall", Color: "green", Width: "w85"}, {Label: "💵 Cost", Color: "green", Width: "w80"}, {Label: "📡 Internet", Color: "yellow", Width: "w50"}, {Label: "👍 Liked", Color: "green", Width: "w90"}, {Label: "👮 Safety", Color: "green", Width: "w95"}}},
			{Type: "today_pick", Title: "Visit place in Europe with Good NightLift", Views: 240, Img: "/visit.webp"},
			{Type: "new_members", Title: "✈️ New Member (549/mo)", Profiles: []Profile{
				{Img: "/visit.webp", HoverCard: &HoverCard{Img: "/user_2.webp", Name: "Sarah K.", Text: "I met my current boyfriend at a Nomads.com meetup. Best decision ever!", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p2.webp", HoverCard: &HoverCard{Img: "/p2.webp", Name: "James L.", Text: "Been traveling for 3 years with Nomads.com. Amazing community!", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p1.webp", HoverCard: &HoverCard{Img: "/p3.webp", Name: "Mia T.", Text: "Found my co-founder at a Bangkok meetup. Still working together!", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p3.webp", HoverCard: &HoverCard{Img: "/p3.webp", Name: "Tom R.", Text: "Nomads.com changed how I work and travel. Highly recommend.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p4.webp", HoverCard: &HoverCard{Img: "/p4.webp", Name: "Anna M.", Text: "Met incredible people from 40+ countries through this platform.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p5.webp", HoverCard: &HoverCard{Img: "/p5.webp", Name: "Leo W.", Text: "Best nomad community online. Always find help wherever I go.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p6.webp", HoverCard: &HoverCard{Img: "/p6.webp", Name: "Nina P.", Text: "Joined 2 years ago. Now I help organize local meetups worldwide.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p8.webp", HoverCard: &HoverCard{Img: "/p8.webp", Name: "Chris D.", Text: "Found my first remote job through a connection at a meetup.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p9.webp", HoverCard: &HoverCard{Img: "/p9.webp", Name: "Yuki S.", Text: "Nomads.com helped me find affordable housing in 12 cities.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p10.webp", HoverCard: &HoverCard{Img: "/p10.webp", Name: "Lena B.", Text: "The data on cost of living is incredibly accurate and helpful.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p11.webp", HoverCard: &HoverCard{Img: "/p11.webp", Name: "Omar H.", Text: "Connected with 50+ nomads in Bali through this platform.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p12.webp", HoverCard: &HoverCard{Img: "/p12.webp", Name: "Sofia V.", Text: "Every city I visit, I find Nomads.com members to explore with.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p13.webp", HoverCard: &HoverCard{Img: "/p13.webp", Name: "Kai N.", Text: "Started as a solo traveler, now I have friends in every timezone.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p14.webp", HoverCard: &HoverCard{Img: "/p14.webp", Name: "Zoe C.", Text: "The meetup feature is my favorite — always well organized.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p1.webp", HoverCard: &HoverCard{Img: "/p1.webp", Name: "Ryan F.", Text: "Nomads.com is the only platform I trust for city rankings.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p14.webp", HoverCard: &HoverCard{Img: "/p14.webp", Name: "Maya L.", Text: "Moved to 6 countries last year. Nomads.com guided every choice.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p14.webp", HoverCard: &HoverCard{Img: "/p14.webp", Name: "Alex T.", Text: "The internet speed data alone is worth the membership.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p1.webp", HoverCard: &HoverCard{Img: "/p1.webp", Name: "Iris W.", Text: "Found my remote team through Nomads.com connections.", Privacy: "Hidden for non-members due to privacy"}},
				{Img: "/p14.webp", HoverCard: &HoverCard{Img: "/p14.webp", Name: "Ben K.", Text: "3 years, 30 countries, 1 platform. Nomads.com forever.", Privacy: "Hidden for non-members due to privacy"}},
			}},
			{Type: "ad", AdImg: "/get_legel.avif", AdTitle: "Get legal residency in ES Spain or PT Portugal. Your one-stop-shop for all your moving needs.", AdBtn: "Get legal"},
			{Type: "chat", Title: "😍 New Nomad.com Chat", Img: "/join-modal-telegram.png"},
		},
	}
}
