package data

type MediaLogo struct {
	Name string
	Src  string
}

type CurveConfig struct {
	Title     string
	CurveFill string
	Logos     []MediaLogo
}

func GetCurveData() CurveConfig {
	return CurveConfig{
		Title:     "as seen on",
		CurveFill: "#f5f5f5",
		Logos: []MediaLogo{
			{Name: "New York Times", Src: "/newyorktimes.png"},
			{Name: "Financial Times", Src: "/ft.png"},
			{Name: "BBC", Src: "/bbc(1).png"},
			{Name: "CNN", Src: "/cnn.png"},
			{Name: "USA Today", Src: "/usa-today.png"},
			{Name: "CNBC", Src: "/cnbc.png"},
			{Name: "Guardian", Src: "/guardian.png"},
			{Name: "Politico", Src: "/politico.png"},
		},
	}
}
