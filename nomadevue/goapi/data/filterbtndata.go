package data

type FilterBtnConfig struct {
	Label   string
	Tooltip string
}

func GetFilterBtnData() FilterBtnConfig {
	return FilterBtnConfig{
		Label:   "Filters",
		Tooltip: "Click to open now double click to home",
	}
}
