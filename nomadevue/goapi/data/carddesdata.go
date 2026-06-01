package data

type PressCard struct {
	Quote string
	Img   string
	Alt   string
	Class string
}

func GetPressCardData() []PressCard {
	return []PressCard{
		{
			Quote: "nomads.com ranks destinations that are accommodating to digital nomads, based on factors like cost of living, internet speed and weather",
			Img:   "/newyorktimes.png",
			Alt:   "new york times",
			Class: "card-left-box",
		},
		{
			Quote: "the rankings of nomads.com's cities are constantly in flux (all the data is refreshed in real-time based on user input)",
			Img:   "/bbc(1).png",
			Alt:   "bbc",
			Class: "card-center-box",
		},
		{
			Quote: "nomads.com is a kayak-like aggregator for potential work destinations, ranking internet, price, and safety",
			Img:   "/techcrunch.png",
			Alt:   "techcrunch",
			Class: "card-right-box",
		},
	}
}
