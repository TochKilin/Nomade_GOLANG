package data

type DropdownItem struct {
	Text  string
	URL   string
	Badge string
}

type DropdownSection struct {
	Section interface{}
	Items   []DropdownItem
}

func GetLogodropdownData() []DropdownSection {
	return []DropdownSection{
		{
			Section: nil,
			Items: []DropdownItem{
				{Text: "🌍 Join Nomads.com", URL: "", Badge: ""},
				{Text: "🤝 Login", URL: "", Badge: ""},
			},
		},
		{
			Section: "COMMUNITY",
			Items: []DropdownItem{
				{Text: "📸 Explore", URL: "", Badge: ""},
				{Text: "🎒 NomadGPT", URL: "", Badge: ""},
				{Text: "📷 Vote on photos", URL: "", Badge: ""},
				{Text: "📅 Residence calendar", URL: "", Badge: ""},
				{Text: "💸 FIRE calculator", URL: "", Badge: ""},
				{Text: "☁️ Climate finder", URL: "", Badge: ""},
				{Text: "💥 Fastest growing", URL: "", Badge: ""},
				{Text: "📊 Nomad stats", URL: "", Badge: "NEW"},
				{Text: "🧪 State of remote work", URL: "", Badge: "NEW"},
				{Text: "📜 History of nomads", URL: "", Badge: "NEW"},
				{Text: "🕸️ Network graph", URL: "", Badge: ""},
				{Text: "🔌 Fastest internet", URL: "", Badge: ""},
				{Text: "🏆 Best place now", URL: "", Badge: ""},
				{Text: "🔮 Random place", URL: "", Badge: ""},
				{Text: "🔮 Random good place", URL: "", Badge: ""},
				{Text: "💥 Fastest growing", URL: "", Badge: ""},
				{Text: "📊 Nomad stats", URL: "", Badge: "NEW"},
				{Text: "🧪 State of remote work", URL: "", Badge: "NEW"},
				{Text: "📜 History of nomads", URL: "", Badge: "NEW"},
				{Text: "🕸️ Network graph", URL: "", Badge: ""},
				{Text: "🔌 Fastest internet", URL: "", Badge: ""},
				{Text: "🏆 Best place now", URL: "", Badge: ""},
				{Text: "🔮 Random place", URL: "", Badge: ""},
				{Text: "🔮 Random good place", URL: "", Badge: ""},
			},
		},
		{
			Section: "TOOLS",
			Items: []DropdownItem{
				{Text: "📸 Explore", URL: "", Badge: ""},
				{Text: "🎒 NomadGPT", URL: "", Badge: ""},
				{Text: "📊 Nomad stats", URL: "", Badge: "NEW"},
				{Text: "🔌 Fastest internet", URL: "", Badge: ""},
				{Text: "🏆 Best place now", URL: "", Badge: ""},
				{Text: "🔮 Random place", URL: "", Badge: ""},
			},
		},
		{
			Section: "HELP",
			Items: []DropdownItem{
				{Text: "💡 Ideas + bugs", URL: "", Badge: ""},
				{Text: "🚀 Changelog", URL: "", Badge: ""},
				{Text: "🛍️ Merch", URL: "", Badge: ""},
				{Text: "⚙️ FAQ & Help", URL: "", Badge: ""},
				{Text: "🧘 TOS & Privacy policy", URL: "", Badge: ""},
			},
		},
	}
}
