package application

// GuideStep is one page of the guide to developer mode (FR-005).
type GuideStep struct {
	Title string
	Lead  string
	// Do lists what the user does; words between asterisks are the tablet's own.
	Do []string
	// Drawing names the picture of what to look for.
	Drawing string
	// Agree is true of the step whose box must be ticked before going on.
	Agree bool
	// Erases is true of the steps that lead to developer mode.
	Erases bool
}

// guide is the whole of it, in order: keeping the documents safe comes before any step
// that leads to developer mode (FR-003). The menu names are still to be read off a real tablet.
var guide = []GuideStep{
	{
		Title: "Sync your documents", Drawing: "sync",
		Lead: "Your documents are only safe if they are somewhere else as well.",
		Do: []string{
			"Charge the tablet to at least 30%.",
			"Connect it to Wi-Fi.",
			"Open every older document you want to keep. Without a Connect subscription, only those opened in the last 50 days sync.",
			"Tap *Menu*, *Settings*, *Cloud*, then *Check sync*.",
		},
	},
	{
		Title: "Check they arrived", Drawing: "documents", Agree: true,
		Lead: "Look with your own eyes before going on.",
		Do: []string{
			"Open the reMarkable app on this computer or your phone. The web app at app.remarkable.com does as well.",
			"Check that every document and folder is there.",
			"No account? Turn on the *USB web interface* in Settings, General, Storage. Then open http://10.11.99.1 and download each document.",
		},
	},
	{
		Title: "Open Settings", Drawing: "settings", Erases: true,
		Lead: "Everything from here is done on the tablet.",
		Do:   []string{"Tap *Menu* at the top left.", "Tap *Settings*.", "Tap *General*."},
	},
	{
		Title: "Find the software page", Drawing: "software", Erases: true,
		Lead: "It is where the tablet shows its software version.",
		Do:   []string{"Tap *Paper Tablet*.", "Tap *Software*.", "Tap *Advanced*."},
	},
	{
		Title: "Open Developer Mode", Drawing: "advanced", Erases: true,
		Lead: "You are one step away from the part that erases the tablet.",
		Do: []string{
			"Tap *Developer Mode*.",
			"Read what the tablet tells you. It says the same as we did: everything on it will be erased.",
		},
	},
	{
		Title: "Turn it on", Drawing: "enable", Erases: true,
		Lead: "This is the step that cannot be taken back.",
		Do: []string{
			"Tap *Enable*.",
			"Follow the tablet: it asks you to confirm with the power button.",
			"The tablet erases itself and restarts. Leave it alone until it has finished.",
		},
	},
	{
		Title: "Set the tablet up again", Drawing: "welcome", Erases: true,
		Lead: "It now behaves like a new one.",
		Do: []string{
			"Choose the language and join your Wi-Fi.",
			"Pair it with the same reMarkable account to get your documents back.",
			"From now on it shows a notice each time it starts. That is normal; it cannot be removed.",
		},
	},
	{
		Title: "Plug in the cable", Drawing: "cable", Erases: true,
		Lead: "Use the cable that came with the tablet.",
		Do:   []string{"Connect the tablet to this computer.", "Wake it and leave it on its home page."},
	},
}

// GuideSteps gives the pages of the guide that may be shown: until the user has agreed
// that the tablet will be erased, none that leads to it (FR-004).
func GuideSteps(agreed bool) []GuideStep {
	var steps []GuideStep
	for _, s := range guide {
		if agreed || !s.Erases {
			steps = append(steps, s)
		}
	}
	return steps
}

// GuideStepAt gives one page, counted from nought; ErrNotAgreed for one that may not be
// shown yet.
func GuideStepAt(at int, agreed bool) (GuideStep, error) {
	steps := GuideSteps(agreed)
	if at < 0 || at >= len(steps) {
		return GuideStep{}, ErrNotAgreed
	}
	return steps[at], nil
}
