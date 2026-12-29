package main

import "inkfoundry/internal/infrastructure/home"

// donateAddress is the donation page all the PaperDev apps share.
const donateAddress = "https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"

// repository is where InkFoundry's own releases are published.
const repository = "oernster/InkFoundry"

// About is what the About screen says (FR-114).
type About struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	// By names the author with the licence in a sentence.
	By      string   `json:"by"`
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
		Name: home.Product, Version: version,
		By: "By Oliver Ernster. Free software under the GNU General Public License, version 3.",
		Credits: []Credit{
			{"Installed on your tablet", []string{"xovi by asivery, LGPL-3.0", "AppLoad and the xovi extensions by asivery, GPL-3.0"}},
			{"With thanks to", []string{"remagic by Maxime, MIT, whose way of preparing the tablet InkFoundry follows"}},
			{"Places looked up by", []string{"Open-Meteo, postcodes.io and Zippopotam.us"}},
			{"Built with", []string{"Wails by Lea Anthony, MIT", "Go's crypto and sys libraries, BSD-3-Clause", "go-ole by Yasuhiro Matsumoto, MIT", "go-keyring by Zalando, MIT", "React by Meta, MIT"}},
		},
		Disclaimer: "Not made or endorsed by reMarkable.",
	}
}
