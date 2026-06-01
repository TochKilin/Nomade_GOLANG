package data

type SelectOptionchose struct {
	Text string
}

type ScoreSection struct {
	Title interface{}
	Items []SelectOptionchose
}

type SelectDropdownResponse struct {
	Compare struct {
		Text    string
		Tooltip string
	}
	ViewOption struct {
		Tooltip string
		Items   []SelectOptionchose
	}
	ScoreOption struct {
		Tooltip  string
		Sections []ScoreSection
	}
	JoinBtn struct {
		Text string
	}
}

func GetSelectDropdownData() SelectDropdownResponse {
	return SelectDropdownResponse{
		Compare: struct {
			Text    string
			Tooltip string
		}{
			Text:    "Compare",
			Tooltip: "Change the current view to see place in another place",
		},
		ViewOption: struct {
			Tooltip string
			Items   []SelectOptionchose
		}{
			Tooltip: "Switch to grid view",
			Items: []SelectOptionchose{
				{Text: "Grid view"},
				{Text: "Map view"},
				{Text: "Chart view"},
			},
		},
		ScoreOption: struct {
			Tooltip  string
			Sections []ScoreSection
		}{
			Tooltip: "Switch to grid view",
			Sections: []ScoreSection{
				{
					Title: nil,
					Items: []SelectOptionchose{
						{Text: "Nomad Score"},
						{Text: "Quality of life score"},
						{Text: "Internet speed"},
						{Text: "Safety"},
						{Text: "Solomad score"},
						{Text: "Family score"},
						{Text: "Quality of life score"},
						{Text: "Your Score"},
						{Text: "Cost for nomad"},
						{Text: "Internet speed"},
						{Text: "Fun"},
						{Text: "Safety"},
						{Text: "Temperature (now)"},
						{Text: "Temperature (feels like, now)"},
						{Text: "Temperature (annual avg)"},
						{Text: "Air quality (now)"},
						{Text: "Air quality (annual avg)"},
						{Text: "AC prevalence %"},
						{Text: "Humidity (now)"},
					},
				},
				{
					Title: "Social",
					Items: []SelectOptionchose{
						{Text: "Members rating"},
						{Text: "Nomads there now"},
					},
				},
			},
		},
		JoinBtn: struct {
			Text string
		}{
			Text: "Join Nomads.com",
		},
	}
}
