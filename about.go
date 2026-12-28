package main

import _ "embed"

//go:embed LICENSE
var licence string

// donateAddress is the donation page all the PaperDev apps share.
const donateAddress = "https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"

// About is what the About screen says (FR-114).
type About struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	// By names the author with the licence in a sentence; Licence is its whole text.
	By      string   `json:"by"`
	Licence string   `json:"licence"`
	Credits []Credit `json:"credits"`
	// Disclaimer says whose program this is not.
	Disclaimer string `json:"disclaimer"`
}

// Credit is a heading with the works of others under it.
type Credit struct {
	Title string   `json:"title"`
	Lines []string `json:"lines"`
}

func about() About {
	return About{
		Name: product, Version: version, Licence: licence,
		By: "By Oliver Ernster. Free software under the GNU General Public License, version 3.",
		Credits: []Credit{
			{"Installed on your tablet", []string{"xovi by asivery, LGPL-3.0", "AppLoad and the xovi extensions by asivery, GPL-3.0"}},
			{"With thanks to", []string{"remagic by Maxime, MIT, whose way of preparing the tablet InkFoundry follows"}},
			{"Places looked up by", []string{"Open-Meteo, postcodes.io and Zippopotam.us"}},
			{"Built with", []string{"Wails by Lea Anthony, MIT", "Go's crypto and sys libraries, BSD-3-Clause", "React by Meta, MIT"}},
		},
		Disclaimer: "Not made or endorsed by reMarkable.",
	}
}
