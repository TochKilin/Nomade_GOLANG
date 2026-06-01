package data

type MobileBtnConfig struct {
	Text    string
	Tooltip string
	Class   string
	Style   string
}

func GetMobileBtnData() []MobileBtnConfig {
	return []MobileBtnConfig{
		{
			Text:    "Grid view",
			Tooltip: "Switch to grid view",
			Class:   "btn-outline f-w-800 tooltip-container hide-filter m-r c-hide",
			Style:   "float: right",
		},
		{
			Text:    "Compare",
			Tooltip: "Switch to grid view",
			Class:   "btn-outline f-w-800 tooltip-container m-l-10 hide-filter m-r",
			Style:   "float: right",
		},
		{
			Text:    "Nomad Score",
			Tooltip: "Switch to grid view",
			Class:   "btn-outline nomad-select-score-response f-w-800 tooltip-container m-l-10 hide-filter no-score nomad-score-hide",
			Style:   "float: right",
		},
	}
}
