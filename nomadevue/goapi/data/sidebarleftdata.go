package data

type SidebarItem struct {
	Emoji   string
	Label   string
	Tooltip string
	Border  string
}

type SidebarSelect struct {
	Placeholder string
	Options     []SelectOption
}

type SelectOption struct {
	Value string
	Label string
}

type SidebarGroup struct {
	Type    string
	Items   []SidebarItem
	Selects []SidebarSelect
}

type SidebarSection struct {
	Title  string
	Groups []SidebarGroup
}

type SidebarLeftMenu struct {
	Sections []SidebarSection
}

func GetSidebarLeftMenu() SidebarLeftMenu {
	return SidebarLeftMenu{
		Sections: []SidebarSection{
			{
				Title: "WHAT",
				Groups: []SidebarGroup{
					{
						Type: "grid-3",
						Items: []SidebarItem{
							{Emoji: "🍦", Label: "Cold now", Tooltip: "Temperature<20 aka cold or freezing", Border: "border-r-l"},
							{Emoji: "☁️", Label: "Mild now", Tooltip: "Temperature 20-25", Border: ""},
							{Emoji: "☀️", Label: "Warm now", Tooltip: "Temperature>25", Border: "border-r-r"},
						},
					},
					{
						Type: "grid-3",
						Items: []SidebarItem{
							{Emoji: "💵", Label: "US$1K/mo", Tooltip: "Cost under $1K", Border: "border-r-l"},
							{Emoji: "💸", Label: "US$2K/mo", Tooltip: "Cost under $2K", Border: ""},
							{Emoji: "💰", Label: "US$3K/mo", Tooltip: "Cost under $3K", Border: "border-r-r"},
						},
					},
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🌐", Label: "Fast internet", Tooltip: "Fast internet"},
							{Emoji: "🛡️", Label: "Safe", Tooltip: "Cost under $1K"},
							{Emoji: "🍦", Label: "Cold now", Tooltip: "Temperature<20"},
							{Emoji: "☁️", Label: "Mild now", Tooltip: "Temperature 20-25"},
							{Emoji: "📡", Label: "Fast internet", Tooltip: "Fast internet"},
							{Emoji: "💨", Label: "Clean air now", Tooltip: "Clean air now"},
						},
					},
					{
						Type: "grid-2-split",
						Items: []SidebarItem{
							{Emoji: "🍦", Label: "Cold now", Border: "border-r-l"},
							{Emoji: "☀️", Label: "Warm now", Border: "border-r-r"},
						},
					},
				},
			},
			{
				Title: "WHERE",
				Groups: []SidebarGroup{
					{
						Type: "grid-8",
						Items: []SidebarItem{
							{Emoji: "🌎", Label: "North America", Border: "b-d-l"},
							{Emoji: "💃", Label: "Latin America", Border: ""},
							{Emoji: "💃", Label: "Latin America", Border: ""},
							{Emoji: "💃", Label: "Latin America", Border: "b-r-top-right"},
							{Emoji: "🇪🇺", Label: "Europe", Border: "b-d-l-down"},
							{Emoji: "🐘", Label: "Africa", Border: ""},
							{Emoji: "🕌", Label: "Middle East", Border: ""},
							{Emoji: "🏯", Label: "Asia", Border: "b-r-top-left"},
						},
					},
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🌐", Label: "Fast internet", Tooltip: "Fast internet"},
							{Emoji: "🛡️", Label: "Safe", Tooltip: "Safe Temperature<20"},
							{Emoji: "🍦", Label: "Cold now", Tooltip: "Temperature<20"},
							{Emoji: "☁️", Label: "Mild now", Tooltip: "Temperature 20-25"},
							{Emoji: "📡", Label: "Fast internet", Tooltip: "Fast internet"},
							{Emoji: "💨", Label: "Clean air now", Tooltip: "Clean air now"},
							{Emoji: "👍", Label: "Liked by members", Tooltip: "Liked by members"},
							{Emoji: "👍", Label: "Liked by members", Tooltip: "Liked by members"},
						},
					},
				},
			},
			{
				Title: "WHEN",
				Groups: []SidebarGroup{
					{
						Type: "grid-2-split",
						Items: []SidebarItem{
							{Emoji: "🍦", Label: "Cold now", Border: "border-r-l"},
							{Emoji: "☀️", Label: "Warm now", Border: "border-r-r"},
						},
					},
					{
						Type: "grid-6",
						Items: []SidebarItem{
							{Label: "Jan", Border: "b-d-l"},
							{Label: "Feb", Border: ""},
							{Label: "Mar", Border: ""},
							{Label: "Apr", Border: ""},
							{Label: "May", Border: ""},
							{Label: "Jun", Border: "b-r-top-right"},
							{Label: "Jul", Border: "b-d-l-down"},
							{Label: "Aug", Border: ""},
							{Label: "Sep", Border: ""},
							{Label: "Oct", Border: ""},
							{Label: "Nov", Border: ""},
							{Label: "Dec", Border: "b-r-top-left"},
						},
					},
				},
			},
			{
				Title: "REVIEW BY MEMBER",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🌐", Label: "Fast internet", Tooltip: "Fast internet"},
							{Emoji: "🛡️", Label: "Safe", Tooltip: "Safe"},
							{Emoji: "🍦", Label: "Cold now", Tooltip: "Temperature<20"},
							{Emoji: "☁️", Label: "Mild now", Tooltip: "Temperature 20-25"},
							{Emoji: "📡", Label: "Fast internet", Tooltip: "Fast internet"},
							{Emoji: "💨", Label: "Clean air now", Tooltip: "Clean air"},
						},
					},
				},
			},
			{
				Title: "VISA FREE FOR (>30 DAYS)",
				Groups: []SidebarGroup{
					{
						Type: "passport-select",
						Selects: []SidebarSelect{
							{
								Placeholder: "Select your passport",
								Options: []SelectOption{
									{Value: "kh", Label: "Cambodia 🇰🇭"},
									{Value: "us", Label: "United States 🇺🇸"},
								},
							},
							{
								Placeholder: "Select your partner's passport",
								Options: []SelectOption{
									{Value: "kh", Label: "Cambodia 🇰🇭"},
									{Value: "th", Label: "Vietnam 🇹🇭"},
								},
							},
							{
								Placeholder: "Select your friend's passport",
								Options: []SelectOption{
									{Value: "kh", Label: "Cambodia 🇰🇭"},
									{Value: "kr", Label: "South Korea 🇰🇷"},
								},
							},
						},
					},
				},
			},
			{
				Title: "HOW",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🌐", Label: "Fast internet"},
							{Emoji: "🛡️", Label: "Safe"},
							{Emoji: "🍦", Label: "Cold now"},
							{Emoji: "☁️", Label: "Mild now"},
							{Emoji: "📡", Label: "Fast internet"},
							{Emoji: "💨", Label: "Clean air now"},
							{Emoji: "🌐", Label: "Fast internet"},
							{Emoji: "🛡️", Label: "Safe"},
							{Emoji: "🍦", Label: "Cold now"},
						},
					},
				},
			},
			{
				Title: "HEALTH",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "💨", Label: "Clean air (now)"},
							{Emoji: "💨", Label: "Clean air (all year)"},
							{Emoji: "❄️", Label: "Has AC"},
							{Emoji: "❄️", Label: "Has AC or is cold"},
							{Emoji: "🏥", Label: "Good hospitals"},
							{Emoji: "🚬", Label: "No smoking"},
							{Emoji: "🍺", Label: "No alcohol"},
							{Emoji: "⚖️", Label: "Not overweight"},
							{Emoji: "⚖️", Label: "Not obese"},
						},
					},
				},
			},
			{
				Title: "MEMBER DATA",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "👍", Label: "Top rated"},
							{Emoji: "🖼️", Label: "You've already been"},
							{Emoji: "❤️", Label: "In your favorites"},
							{Emoji: "♻️", Label: "High return rate"},
							{Emoji: "📅", Label: "Long stay"},
							{Emoji: "👱", Label: "For men"},
						},
					},
					{
						Type: "grid-2-split",
						Items: []SidebarItem{
							{Emoji: "👱", Label: "For men", Border: "border-r-l"},
							{Emoji: "👱‍♀️", Label: "For women", Border: "border-r-r"},
						},
					},
				},
			},
			{
				Title: "SIZE",
				Groups: []SidebarGroup{
					{
						Type: "grid-5",
						Items: []SidebarItem{
							{Emoji: "🧑‍🌾", Label: "Village (<1K)"},
							{Emoji: "🏘️", Label: "Town (1K-10K)"},
							{Emoji: "🌉", Label: "City (100K-1M)"},
							{Emoji: "🌃", Label: "Metropolis (1M-10M)"},
							{Emoji: "🌆", Label: "Megacity (10M+)"},
						},
					},
				},
			},
			{
				Title: "GREAT FOR",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🎒", Label: "For nomads"},
							{Emoji: "💻", Label: "For remote work"},
							{Emoji: "🎒", Label: "For backpackers"},
							{Emoji: "🚀", Label: "For startups"},
							{Emoji: "👪", Label: "For families"},
							{Emoji: "👶", Label: "To raise kids"},
						},
					},
				},
			},
			{
				Title: "CLIMATE",
				Groups: []SidebarGroup{
					{
						Type: "grid-5",
						Items: []SidebarItem{
							{Emoji: "🧑‍🌾", Label: "Village (<1K)"},
							{Emoji: "🏘️", Label: "Town (1K-10K)"},
							{Emoji: "🌉", Label: "City (100K-1M)"},
							{Emoji: "🌃", Label: "Metropolis (1M-10M)"},
							{Emoji: "🌆", Label: "Megacity (10M+)"},
						},
					},
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🎒", Label: "For nomads"},
							{Emoji: "💻", Label: "For remote work"},
						},
					},
				},
			},
			{
				Title: "INVESTMENT",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🚢", Label: "Foreign land ownership"},
							{Emoji: "🚢", Label: "Foreign real estate"},
							{Emoji: "🏠", Label: "Very profitable to buy"},
							{Emoji: "🏠", Label: "Profitable to be landlord"},
						},
					},
				},
			},
			{
				Title: "COST",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🏨", Label: "Cheap hotels"},
							{Emoji: "🏠", Label: "Cheap Airbnbs"},
							{Emoji: "🏡", Label: "Cheap rent"},
							{Emoji: "🏡", Label: "Cheap real estate"},
							{Emoji: "💵", Label: "Cheap life"},
							{Emoji: "🎒", Label: "Cheap backpacking"},
						},
					},
				},
			},
			{
				Title: "DEVELOPMENT",
				Groups: []SidebarGroup{
					{
						Type: "grid-2-split",
						Items: []SidebarItem{
							{Emoji: "👍", Label: "Developed", Border: "border-r-l"},
							{Emoji: "👎", Label: "Underdeveloped", Border: "border-r-r"},
						},
					},
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🛫", Label: "Great airlines"},
							{Emoji: "🧳", Label: "No lost luggage"},
							{Emoji: "🏡", Label: "Cheap rent"},
							{Emoji: "🗨️", Label: "Freedom of speech"},
							{Emoji: "🌆", Label: "Major economic hub"},
							{Emoji: "🌎", Label: "OECD member"},
							{Emoji: "🧭", Label: "NATO member"},
							{Emoji: "⚖️", Label: "Free economy"},
							{Emoji: "🔴", Label: "ASEAN member"},
							{Emoji: "🎓", Label: "High educated"},
							{Emoji: "🎓", Label: "High PISA score"},
							{Emoji: "🧠", Label: "Very intelligent"},
							{Emoji: "⚡", Label: "No power outages"},
							{Emoji: "📦", Label: "High quality products"},
						},
					},
				},
			},
			{
				Title: "QUALITY OF LIFE",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🧹", Label: "Clean city"},
							{Emoji: "🤮", Label: "No food poisoning"},
							{Emoji: "🌲", Label: "Silent place"},
							{Emoji: "🪳", Label: "No insects"},
							{Emoji: "💡", Label: "Low light pollution"},
							{Emoji: "🏭", Label: "Low CO2 emissions"},
							{Emoji: "🌲", Label: "Sustainable"},
							{Emoji: "🚰", Label: "Drinkable tap water"},
							{Emoji: "🏪", Label: "24/7 city"},
							{Emoji: "👗", Label: "Has ZARA store"},
							{Emoji: "🛍️", Label: "Has big malls"},
							{Emoji: "🍏", Label: "Has Apple Store"},
							{Emoji: "💳", Label: "Has Stripe"},
							{Emoji: "😊", Label: "Happy people"},
							{Emoji: "😋", Label: "Fun"},
							{Emoji: "🌿", Label: "Legal weed"},
							{Emoji: "🍑", Label: "Legal OnlyFans"},
							{Emoji: "🚦", Label: "Short commute"},
						},
					},
				},
			},
			{
				Title: "DATING + SOCIAL",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🧹", Label: "Clean city"},
							{Emoji: "🧳", Label: "No lost luggage"},
							{Emoji: "🤮", Label: "No food poisoning"},
							{Emoji: "🌲", Label: "Silent place"},
							{Emoji: "🪳", Label: "No insects"},
							{Emoji: "💡", Label: "Low light pollution"},
							{Emoji: "🏭", Label: "Low CO2 emissions"},
							{Emoji: "🌲", Label: "Sustainable"},
							{Emoji: "🚰", Label: "Drinkable tap water"},
							{Emoji: "🏪", Label: "24/7 city"},
							{Emoji: "😊", Label: "Happy people"},
							{Emoji: "😋", Label: "Fun"},
						},
					},
				},
			},
			{
				Title: "POPULAR AND GENERATION",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🎮", Label: "For Gen Z"},
							{Emoji: "📱", Label: "For Millennials"},
							{Emoji: "💿", Label: "For Gen X"},
							{Emoji: "🎂", Label: "For Boomers"},
							{Emoji: "👶", Label: "For Gen Beta"},
							{Emoji: "👶", Label: "For Gen Alpha"},
						},
					},
				},
			},
			{
				Title: "GEOGRAPHY & SAFETY",
				Groups: []SidebarGroup{
					{
						Type: "grid-3",
						Items: []SidebarItem{
							{Emoji: "🌊", Label: "Below sea level", Border: "border-r-l"},
							{Emoji: "🌱", Label: "Low altitude", Border: ""},
							{Emoji: "▲", Label: "High altitude", Border: "border-r-r"},
						},
					},
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🌊", Label: "Climate change risk"},
							{Emoji: "🌩️", Label: "No natural disasters"},
							{Emoji: "🌋", Label: "No earthquake risk"},
							{Emoji: "💣", Label: "No terror threat"},
							{Emoji: "💥", Label: "No armed conflict"},
							{Emoji: "🏝️", Label: "Island"},
							{Emoji: "🥔", Label: "Not an island"},
							{Emoji: "🏔️", Label: "Mountains"},
						},
					},
				},
			},
			{
				Title: "NIGHTLIFE & LEISURE",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🎲", Label: "Gambling"},
							{Emoji: "🎧", Label: "EDM music"},
							{Emoji: "💃", Label: "Good nightlife"},
							{Emoji: "🌶️", Label: "Adult nightlife"},
							{Emoji: "💆", Label: "Spas"},
							{Emoji: "🌲", Label: "Near parks"},
						},
					},
				},
			},
			{
				Title: "CULTURE",
				Groups: []SidebarGroup{
					{
						Type: "grid-2-split",
						Items: []SidebarItem{
							{Emoji: "👦", Label: "Individualist culture", Border: "border-r-l"},
							{Emoji: "🤝", Label: "Collectivist culture", Border: "border-r-r"},
						},
					},
					{
						Type: "grid-2-split",
						Items: []SidebarItem{
							{Emoji: "💥", Label: "Short term culture", Border: "border-r-l"},
							{Emoji: "📈", Label: "Long term culture", Border: "border-r-r"},
						},
					},
					{
						Type: "grid-2-split",
						Items: []SidebarItem{
							{Emoji: "💃", Label: "Loose culture", Border: "border-r-l"},
							{Emoji: "🏘️", Label: "Strict culture", Border: "border-r-r"},
						},
					},
				},
			},
			{
				Title: "TIMEZONE",
				Groups: []SidebarGroup{
					{
						Type: "grid-10",
						Items: []SidebarItem{
							{Label: "-12", Border: "b-d-l"},
							{Label: "-11"}, {Label: "-10"}, {Label: "-9"},
							{Label: "-8"}, {Label: "-7"}, {Label: "-6"},
							{Label: "-5"}, {Label: "-4"}, {Label: "-3"},
							{Label: "-2"}, {Label: "-1"}, {Label: "UTC"},
							{Label: "+1"}, {Label: "+2"}, {Label: "+3"},
							{Label: "+4"}, {Label: "+5"}, {Label: "+6"},
							{Label: "+7"}, {Label: "+8"}, {Label: "+9"},
							{Label: "+10"}, {Label: "+11"},
							{Label: "+12", Border: "b-r-top-left"},
						},
					},
				},
			},
			{
				Title: "LANGUAGE",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "🇬🇧", Label: "English"},
							{Emoji: "🇪🇸", Label: "Spanish"},
							{Emoji: "🇫🇷", Label: "French"},
							{Emoji: "🇸🇦", Label: "Arabic"},
							{Emoji: "🇮🇳", Label: "Hindi"},
							{Emoji: "🇨🇳", Label: "Chinese"},
							{Emoji: "🇳🇱", Label: "Dutch"},
						},
					},
				},
			},
			{
				Title: "MISC",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "₿", Label: "Legal Bitcoin"},
							{Emoji: "📈", Label: "Consistently growing"},
							{Emoji: "📈", Label: "Fast growing"},
							{Emoji: "🎒", Label: "Few nomads have been"},
						},
					},
				},
			},
			{
				Title: "NEGATIVE",
				Groups: []SidebarGroup{
					{
						Type: "grid-2",
						Items: []SidebarItem{
							{Emoji: "₿", Label: "Legal Bitcoin"},
							{Emoji: "📈", Label: "Consistently growing"},
							{Emoji: "📈", Label: "Fast growing"},
							{Emoji: "🎒", Label: "Few nomads have been"},
						},
					},
				},
			},
		},
	}
}
