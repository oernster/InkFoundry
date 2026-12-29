package window

import (
	"context"

	"inkfoundry/internal/application"
)

// This file looks after the tablet itself: what it is, forgetting it and putting it back.

func (s *Session) tablet(ctx context.Context) screen {
	facts, err := read(ctx, s, application.ReadFacts)
	if err != nil {
		return s.unread(err)
	}
	forget, putBack := risky("forget", "Forget…"), risky("putback", "Put back…")
	words, button := s.prepared(facts)
	scene := Scene{
		Screen: screenTablet, Title: "Your tablet",
		Facts: []Fact{
			{Name: "Address", Value: s.link.Address() + ", over Wi-Fi"},
			{Name: "Software", Value: facts.Software},
			{Name: "Free room", Value: application.Spare(facts.Free)},
			{Name: "AppLoad", Value: words, Action: button},
			{Name: "Wi-Fi access", Value: "On"},
		},
		Boxes: []Box{
			{Title: "Forget this computer", Words: "Takes this computer's key off the tablet. The apps stay.", Action: &forget},
		},
		Actions: []Action{goAhead("apps", "Back to the apps")},
	}
	if s.link.OnCable() {
		scene.Facts[0].Value = s.link.Address() + ", on the cable"
	}
	ways := []way{
		{scene.Actions[0], s.route}, {forget, s.forget}, {putBack, s.putBack},
		{action("ready", ""), s.readied(facts, s.tablet)}, {action("wifi", ""), s.offerWiFi(s.tablet)},
	}
	if s.link.Known.Address == "" {
		turnOn := action("wifi", "Turn on…")
		scene.Facts[4].Value, scene.Facts[4].Action = "Not used by this computer yet", &turnOn
	}
	if facts.Preparation.Installed {
		scene.Boxes = append(scene.Boxes, Box{
			Title: "Put the tablet back", Words: "Removes all the apps, AppLoad and xovi. Your notes and what the apps saved stay.", Action: &putBack,
		})
	}
	return s.follow(ctx, scene, nil, ways...)
}

// forget takes this computer's key off the tablet once the user agrees (FR-027).
func (s *Session) forget(ctx context.Context) screen {
	forgetting := func(ctx context.Context) screen {
		s.working("Forgetting this computer", "Taking its key off the tablet")
		identity := s.link.Known.Identity
		if err := s.Finder.Forget(ctx, s.link); err != nil {
			s.Log.Line("forgetting: " + err.Error())
			return s.offerForgetHere([]string{identity}, "The tablet could not be reached",
				"So it still holds this computer's key. You can try again or forget the tablet on this computer alone.")
		}
		s.drop()
		return s.forgotten
	}
	return s.offer(ctx, Scene{
		Screen: screenPlain, Title: "Forget this computer?",
		Lead: "Its key is taken off the tablet and this computer no longer knows the tablet. The apps stay on the tablet " +
			"and go on working. To come back, you need the tablet's password.",
	}, way{action("cancel", "Cancel"), s.tablet}, way{risky("forget", "Forget this computer"), forgetting})
}

func (s *Session) forgotten(ctx context.Context) screen {
	return s.ended(ctx, application.Verdict{
		Good: true, Title: "This computer has forgotten the tablet", Lead: "To come back, connect it and type the password again.",
	}, s.quit(), way{goAhead("again", "Begin again"), s.opening})
}

// forgetHere forgets the known tablets that could not be reached (FR-028).
func (s *Session) forgetHere(context.Context) screen {
	known, err := s.Finder.Known.Load()
	if err != nil {
		return s.trouble(err, s.opening)
	}
	var identities []string
	for _, k := range known {
		identities = append(identities, k.Identity)
	}
	return s.offerForgetHere(identities, "Forget "+count(len(identities), "tablet")+" on this computer?",
		"The tablet cannot be reached, so it goes on listing this computer's key. To come back, you need the tablet's password.")
}

func (s *Session) offerForgetHere(identities []string, title, lead string) screen {
	here := func(ctx context.Context) screen {
		s.drop()
		for _, identity := range identities {
			if err := s.Finder.ForgetHere(identity); err != nil {
				return s.trouble(err, s.opening)
			}
		}
		return s.forgotten
	}
	return func(ctx context.Context) screen {
		return s.offer(ctx, Scene{Screen: screenPlain, Title: title, Lead: lead},
			way{risky("forget", "Forget it here"), here}, way{goAhead("again", "Look again"), s.opening})
	}
}

// putBack removes the apps with xovi's whole folder once the user agrees (FR-085). What somebody else put in
// that folder goes with it, so that is said.
func (s *Session) putBack(ctx context.Context) screen {
	held, err := read(ctx, s, application.OnTablet)
	if err != nil {
		return s.unread(err)
	}
	putting := func(ctx context.Context) screen {
		s.work(Scene{
			Title: "Putting the tablet back", Note: "Leave the tablet alone",
			Progress: &Progress{Status: "Removing the apps, AppLoad and xovi. The tablet's screen restarts."},
		}, nil)
		verdict := s.Preparer.PutBack(ctx, s.link)
		if verdict.Good {
			return s.ended(ctx, verdict, way{action("tablet", "Tablet"), s.tablet}, way{goAhead("close", "Close"), nil})
		}
		return s.ended(ctx, verdict, s.quit(), way{goAhead("again", "Try again"), s.putBack})
	}
	return s.offer(ctx, Scene{
		Screen: screenPlain, Title: "Remove all the apps, AppLoad and xovi?",
		Lead: "The normal reMarkable screen stays; your documents are not touched.",
		Boxes: []Box{{Lines: []string{
			"*Goes:* " + count(len(held), "app") + ", AppLoad, xovi and the service that starts them.",
			"*Goes as well:* anything you put in xovi's folder yourself, such as apps and extensions that did not come from InkFoundry.",
			"*Stays:* your notes and settings, what the apps have saved, developer mode, access over Wi-Fi and this computer's key.",
		}}},
	}, way{action("cancel", "Cancel"), s.tablet}, way{risky("putback", "Remove everything"), putting})
}
