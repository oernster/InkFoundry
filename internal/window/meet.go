package window

import (
	"context"
	"errors"
	"fmt"

	"inkfoundry/internal/application"
)

// This file is the first meeting with a tablet: the guide to developer mode, the cable, the
// password and access over Wi-Fi.

func (s *Session) welcome(ctx context.Context) screen {
	on, unsure := goAhead("on", "Developer mode is on"), goAhead("unsure", "It is new or I am not sure")
	return s.follow(ctx, Scene{
		Screen: screenWelcome, Title: "Welcome",
		Lead: "InkFoundry puts the PaperDev apps on your reMarkable Paper Pro. The tablet has to be in developer mode first. Is it?",
		Choices: []Box{
			{Title: on.Label, Words: "Connect the tablet and go on.", Action: &on},
			{Title: unsure.Label, Words: "We will go through it together, starting with keeping your documents safe.", Action: &unsure},
		},
		Actions: []Action{s.quit().Action},
	}, nil, way{on, s.connect}, way{unsure, s.guide(0, false)}, s.quit())
}

// guide shows one page of the guide, counted from nought. The page that asks for the user's
// agreement leads on only once it is given (FR-004).
func (s *Session) guide(at int, agreed bool) screen {
	return func(ctx context.Context) screen {
		step, err := application.GuideStepAt(at, agreed)
		if err != nil {
			return s.guide(0, false)
		}
		all := application.GuideSteps(true)
		back := way{action("back", "Back"), s.guide(at-1, agreed)}
		if at == 0 {
			back.to = s.welcome
		}
		onward := way{goAhead("next", "Next"), nil}
		if at == len(all)-1 {
			onward = way{goAhead("next", "Connect"), s.connect}
		}
		scene := func() Scene {
			shown := Scene{
				Screen: screenGuide, Title: step.Title, Lead: step.Lead, Steps: step.Do, Drawing: step.Drawing,
				Guide: &Guide{Step: at + 1, Of: len(all)}, Actions: []Action{back.Action},
			}
			if step.Agree {
				shown.Tick = &Tick{
					Name: "agree", On: agreed, Label: "I have backed up; I know this erases the tablet",
					Warning: "Turning on developer mode erases everything on the tablet.",
				}
			}
			if step.Agree && !agreed {
				shown.Note = "Next appears once the box is ticked"
				return shown
			}
			shown.Actions = append(shown.Actions, onward.Action)
			return shown
		}
		key, _ := s.ask(ctx, scene(), func(_ string, on bool) Scene { agreed = on; return scene() })
		switch {
		case key == "back":
			return back.to
		case key == "next" && onward.to == nil:
			return s.guide(at+1, agreed)
		case key == "next":
			return onward.to
		}
		return s.left(key)
	}
}

// connect waits for a tablet on the cable (FR-010, FR-011).
func (s *Session) connect(ctx context.Context) screen {
	s.drop()
	watching, stop := context.WithCancel(ctx)
	defer stop()
	waiting := Scene{
		Screen: screenPlain, Title: "Connect the tablet", Lead: "Plug it into this computer with its USB-C cable, then wake it.",
		Drawing: "cable", Boxes: []Box{{Words: "Looking for the tablet on the cable…"}},
		Note:    "The cable is needed only for this first visit. After it, Wi-Fi is enough.",
		Actions: []Action{action("back", "Back")},
	}
	s.turnTo(waiting, map[string]func(){"back": stop})
	checking := false
	news, err := s.Finder.WatchCable(watching, func(n application.CableNews) {
		if n.Check && !checking {
			checking = true
			s.amend(func(now *Scene) {
				now.Title, now.Lead, now.Drawing = "No tablet has answered yet", "InkFoundry is still looking. Meanwhile, check these:", ""
				now.Boxes = []Box{{Lines: []string{
					"The cable is in at both ends. A cable made only for charging will not do.",
					"The tablet is awake: press its power button once. Type its passcode if it asks for one.",
					"It is plugged into the computer itself. A hub can stand in the way, so try another port.",
					"Developer mode is on. Go back and choose \"It is new or I am not sure\" to see how.",
				}}}
			})
		}
	})
	switch {
	case ctx.Err() != nil:
		return nil
	case watching.Err() != nil:
		return s.welcome
	case err != nil:
		return s.trouble(err, s.connect)
	case news.Unrecorded:
		// It is said to be a new or a reset tablet before anything is tried on it (FR-026).
		return s.password(news.Identity, true, "")
	}
	link, err := s.Finder.OpenCable(ctx, news.Identity)
	if errors.Is(err, application.ErrNeedsPassword) {
		return s.password(news.Identity, false, "")
	}
	return s.met(link, err)
}

// password asks for the tablet's password, which is used once and kept nowhere (FR-012, FR-013).
func (s *Session) password(identity string, unrecorded bool, problem string) screen {
	return func(ctx context.Context) screen {
		scene := Scene{
			Screen: screenPassword, Title: "Type the tablet's password", Lead: "You need it only this once.", Drawing: "password",
			Steps: []string{
				"On the tablet, open *Settings*, then *General*, *Help*, *About*.",
				"Tap *Copyrights and Licenses*.",
				"Find the password under *General Information*. Capitals matter.",
			},
			Field: &Field{
				Label: "Password", Secret: true, Send: goAhead("send", "Connect"), Problem: problem,
				Hint: "InkFoundry then gives this computer a key of its own, so the tablet will not ask again.",
			},
			Note: "The password is never saved", Actions: []Action{action("back", "Back")},
		}
		if unrecorded {
			scene.Title = "This is a new or reset tablet"
			scene.Lead = "It is not one this computer knows. Type its password to connect it."
		}
		key, typed := s.ask(ctx, scene, nil)
		switch key {
		case "back":
			return s.connect
		case "send":
		default:
			return s.left(key)
		}
		s.working("Connecting", "Giving this computer a key to the tablet")
		link, err := s.Finder.OpenWithPassword(ctx, identity, typed)
		if errors.Is(err, application.ErrRefused) {
			return s.password(identity, unrecorded,
				"The tablet did not accept that password. Check capitals and look-alikes such as O and 0, then try again.")
		}
		return s.met(link, err)
	}
}

// met goes on with a tablet that was connected over the cable, else says why it was not.
func (s *Session) met(link *application.Link, err error) screen {
	if wrong := (application.WrongDevice{}); errors.As(err, &wrong) {
		return func(ctx context.Context) screen {
			return s.ended(ctx, application.Verdict{
				Title: "This is not a reMarkable Paper Pro",
				Lead: fmt.Sprintf("The device on the cable calls itself %q. InkFoundry works only with the Paper Pro. "+
					"Nothing on it was changed.", wrong.Model),
			}, s.quit(), way{goAhead("again", "Look again"), s.connect})
		}
	}
	if err != nil {
		return s.trouble(err, s.connect)
	}
	s.link = link
	if link.Known.Address != "" {
		return s.route
	}
	return s.offerWiFi(s.route)
}

// offerWiFi shows the tablet's address and offers access over Wi-Fi (FR-030 to FR-032).
func (s *Session) offerWiFi(then screen) screen {
	return func(ctx context.Context) screen {
		address, err := read(ctx, s, s.Finder.WiFiAddress)
		if errors.Is(err, application.ErrNoWiFi) {
			return s.offer(ctx, Scene{
				Screen: screenPlain, Title: "The tablet is not on Wi-Fi",
				Lead: "You can go on with the cable. To use Wi-Fi later, open *Settings*, *Wi-Fi* on the tablet and join your network.",
			}, way{action("again", "Look again"), s.offerWiFi(then)}, way{goAhead("on", "Go on with the cable"), then})
		}
		if err != nil {
			return s.unread(err)
		}
		return s.offer(ctx, Scene{
			Screen: screenPlain, Title: "Connected", Lead: "This computer now has its own key to the tablet.",
			Boxes: []Box{
				{Title: "The tablet's address on your Wi-Fi is", Lines: []string{address}, Big: true,
					Words: "InkFoundry remembers it. If it changes, InkFoundry finds the tablet again."},
				{Title: "Turn on access over Wi-Fi?", Words: "You can then add and update apps without the cable. " +
					"Only a computer with a key or the password can get in."},
			},
		}, way{action("stay", "Stay on the cable"), then}, way{goAhead("wifi", "Turn on Wi-Fi access"), s.allowWiFi(then)})
	}
}

// allowWiFi turns it on and says whether the tablet answered there (FR-033).
func (s *Session) allowWiFi(then screen) screen {
	return func(ctx context.Context) screen {
		s.working("One moment", "Turning on access over Wi-Fi, then trying it")
		address, err := s.Finder.AllowWiFi(ctx, s.link)
		if err != nil {
			s.Log.Line("Wi-Fi access: " + err.Error())
			return s.ended(ctx, application.Verdict{
				Title: "The tablet did not answer over Wi-Fi",
				Lead: "Access may be on, yet this computer did not reach the tablet there. Check that both are on the same network. " +
					"You can go on with the cable meanwhile.",
			}, way{action("again", "Try again"), s.allowWiFi(then)}, way{goAhead("on", "Go on with the cable"), then})
		}
		return s.offer(ctx, Scene{
			Screen: screenPlain, Title: "Wi-Fi works", Lead: "The tablet answered there. Leave the cable in for this visit if you can: copying is quicker over it. " +
				"After that it is not needed.",
			Boxes: []Box{{Title: "It is at", Lines: []string{address}, Big: true}},
		}, way{goAhead("on", "Go on"), then})
	}
}
