package window

import (
	"context"
	"errors"
	"slices"

	"inkfoundry/internal/application"
)

// This file readies the tablet: what will change, the work and how it ended.

// prepare says what will change and waits for the user's yes (FR-041).
func (s *Session) prepare(ctx context.Context) screen {
	return s.agree(ctx, Scene{
		Screen: screenPlain, Title: "Prepare the tablet",
		Lead: "The apps run inside AppLoad, a community project that is not made by reMarkable. This is done once, then again after each reMarkable update.",
	}, goAhead("prepare", "Prepare the tablet"), s.prepare, s.tablet)
}

// repair does so again after the tablet's software was updated (FR-049).
func (s *Session) repair(ctx context.Context) screen {
	return s.agree(ctx, Scene{
		Screen: screenPlain, Title: "The tablet's software has been updated",
		Lead:   "AppLoad has to be prepared again for it. Your apps and notes are still there.",
		Change: &Change{From: s.link.Known.PreparedFor},
	}, goAhead("prepare", "Prepare it again"), s.repair, s.apps)
}

func (s *Session) agree(ctx context.Context, scene Scene, yes Action, here, later screen) screen {
	catalogue, instead := s.published(ctx, here)
	if instead != nil {
		return instead
	}
	plan, err := read(ctx, s, func(ctx context.Context, l *application.Link) (application.Plan, error) {
		return s.Preparer.Plan(ctx, l, catalogue.Sets)
	})
	if untested := (application.Untested{}); errors.As(err, &untested) {
		return s.ended(ctx, application.Problem(err), way{action("tablet", "Tablet"), s.tablet}, s.quit())
	}
	if err != nil {
		return s.unread(err)
	}
	if len(plan.Stages()) == 0 {
		// Somebody prepared it for this software already: that is noted; nothing is changed.
		s.Preparer.Prepare(ctx, s.link, plan, func(application.Stage) {})
		return s.apps
	}
	if scene.Change != nil {
		scene.Change.To = plan.Software
	}
	scene.Boxes = []Box{
		{Title: "What changes", Lines: plan.Changes()},
		{Title: "What does not", Lines: []string{
			"Your documents and your reMarkable account.",
			"If a step fails, InkFoundry puts the normal reMarkable screen back.",
		}},
	}
	if !plan.Keep {
		scene.Boxes = append(scene.Boxes, Box{Title: "Worth knowing first", Lines: []string{
			"Each step has been tried against a stand-in for the tablet, not yet on a real one without xovi and AppLoad.",
		}})
	}
	return s.offer(ctx, scene, way{action("later", "Not now"), later}, way{yes, s.preparing(plan)})
}

// pace is roughly how long each stage takes beside the others, so the bar moves as time does. The
// table is known to take one to two minutes and the start is watched for 20 seconds; the rest is
// an estimate.
var pace = map[application.Stage]int{
	application.StageDownload: 10, application.StageXovi: 10, application.StageAppLoad: 10,
	application.StageTable: 90, application.StageStart: 40, application.StageAutostart: 5,
}

func (s *Session) preparing(plan application.Plan) screen {
	return func(ctx context.Context) screen {
		all := plan.Stages()
		note := "Leave the tablet alone"
		if s.link.OnCable() {
			note += " and the cable in"
		}
		s.work(Scene{Title: "Preparing the tablet", Note: note, Progress: ladder(all, all[0])}, nil)
		verdict := s.Preparer.Prepare(ctx, s.link, plan, func(stage application.Stage) {
			s.amend(func(now *Scene) {
				if slices.Contains(all, stage) {
					now.Progress = ladder(all, stage)
					return
				}
				now.Progress = undoing(now.Progress, stage)
			})
		})
		if verdict.Good {
			return s.ended(ctx, verdict, way{goAhead("apps", "Choose apps"), s.apps})
		}
		return s.ended(ctx, verdict, s.quit(), way{goAhead("again", "Try again"), s.route})
	}
}

// ladder shows the stages with one of them under way.
func ladder(all []application.Stage, at application.Stage) *Progress {
	p := &Progress{Status: string(at) + ".", Measured: true}
	if at == application.StageTable {
		p.Status += " This step takes one to two minutes."
	}
	state, before, total := stageDone, 0, 0
	for _, stage := range all {
		shown := Stage{Words: string(stage), State: state}
		if stage == at {
			shown.State, state, before = stageNow, "", total
		}
		total += pace[stage]
		p.Stages = append(p.Stages, shown)
	}
	p.Percent = percent(int64(before), int64(total))
	return p
}

// undoing shows the stage that failed, then the way back.
func undoing(p *Progress, back application.Stage) *Progress {
	next := &Progress{Percent: p.Percent, Measured: p.Measured, Status: "A step failed, so InkFoundry is putting the normal screen back."}
	for _, stage := range p.Stages {
		if stage.State == stageNow {
			stage.State = stageBad
		}
		if stage.State != "" {
			next.Stages = append(next.Stages, stage)
		}
	}
	next.Stages = append(next.Stages, Stage{Words: string(back), State: stageNow})
	return next
}

func percent(done, total int64) int {
	if total <= 0 {
		return 0
	}
	return int(min(100, 100*done/total))
}

// startAppLoad starts it on a tablet that was prepared (FR-050).
func (s *Session) startAppLoad(then screen) screen {
	return func(ctx context.Context) screen {
		s.work(Scene{Title: "Starting AppLoad", Note: "Leave the tablet alone", Progress: &Progress{Status: string(application.StageStart) + "."}}, nil)
		verdict := s.Preparer.StartAppLoad(ctx, s.link)
		return s.ended(ctx, verdict, s.quit(), way{goAhead("on", "Go on"), then})
	}
}
