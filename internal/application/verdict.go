package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Verdict is how an operation ended, in the user's words (FR-111). Every operation
// ends in one.
type Verdict struct {
	Good  bool
	Title string
	Lead  string
	// Results names what was done and what was not.
	Results []Result
	// ShowLog is true when the user should be told where the log is (FR-112).
	ShowLog bool
}

// Result is one line of a verdict.
type Result struct {
	Name  string
	OK    bool
	Words string
}

// Words says an error to the user.
func Words(err error) string {
	switch {
	case err == nil:
		return "done"
	case errors.Is(err, context.Canceled):
		return "stopped before it was installed"
	}
	// Two faults joined are one line to the user.
	return strings.ReplaceAll(err.Error(), "\n", "; ")
}

func installedWords(had, now string) string {
	switch had {
	case "":
		return now + " installed"
	case now:
		return now + " installed again"
	}
	return fmt.Sprintf("updated from %s to %s", had, now)
}

// reload is for an AppLoad that was open during the install: it lists a new app only then.
const reload = " If an app is missing from AppLoad's list, press Reload there."

// counted starts the verdict on several apps with how many of them did not work.
func counted(results []Result) (v Verdict, missed int) {
	for _, r := range results {
		if !r.OK {
			missed++
		}
	}
	return Verdict{Results: results, Good: missed == 0, ShowLog: missed > 0}, missed
}

// partly is the title of work that was done to some of the apps only.
func partly(missed, all int, done string) string {
	were := "were"
	if missed == 1 {
		were = "was"
	}
	return fmt.Sprintf("%d of %d apps %s not %s", missed, all, were, done)
}

func installedVerdict(results []Result) Verdict {
	v, missed := counted(results)
	switch {
	case missed == 0:
		v.Title = "Your apps are on the tablet"
		v.Lead = "Open AppLoad from the menu at the top left of My files, then tap an app." + reload
	case missed == len(results):
		v.Title = "Nothing was installed"
		v.Lead = "Every app that was on the tablet before is still there."
	default:
		v.Title = partly(missed, len(results), "installed")
		v.Lead = "The rest are ready to use. An app that was there before still works." + reload
	}
	return v
}

func nothingDoneVerdict(err error) Verdict {
	v := Verdict{Title: "Nothing was changed", Lead: sentence(Words(err)), ShowLog: true}
	if short := (NoRoom{}); errors.As(err, &short) {
		v.Title = "There is not enough room on the tablet"
		v.Lead += " Choose fewer apps or make room on the tablet: More beside an app shows whether what it has saved can be cleared."
		v.ShowLog = false
	}
	return v
}

// sentence makes one of an error's words, which start small.
func sentence(words string) string {
	first, size := utf8.DecodeRuneInString(words)
	return string(unicode.ToUpper(first)) + words[size:] + "."
}

// Problem says what stopped a visit where no work was under way.
func Problem(err error) Verdict {
	v := Verdict{Title: "That did not work", Lead: sentence(Words(err)), ShowLog: true}
	untested := Untested{}
	switch {
	case errors.As(err, &untested):
		v.Title, v.ShowLog = "This tablet's software is not covered yet", false
		v.Lead = fmt.Sprintf("The tablet runs %s. InkFoundry has been tested with %s only, so it changed nothing. "+
			"If another version has been tried since, InkFoundry learns of it by itself: open it again later.",
			untested.Software, strings.Join(untested.Covered, ", "))
	case errors.Is(err, ErrLost), errors.Is(err, ErrNoAnswer):
		v.Title = "The tablet has gone quiet"
		v.Lead += " Wake it with its power button. If it is on the cable, check both ends."
	}
	return v
}

// stageResults words the stages that were done, then the one that was not.
func stageResults(done []Stage, failed Stage, err error) []Result {
	var results []Result
	for _, s := range done {
		results = append(results, Result{Name: string(s), OK: true})
	}
	if err != nil {
		results = append(results, Result{Name: string(failed), Words: Words(err)})
	}
	return results
}

// preparedVerdict ends a preparation that worked. What went wrong after it, such as
// remembering the tablet, does not undo it.
func preparedVerdict(done []Stage, after error) Verdict {
	v := Verdict{
		Good: true, Title: "The tablet is ready", Results: stageResults(done, "", nil),
		Lead: "AppLoad is in the menu at the top left of My files. Now choose your apps.",
	}
	if after != nil {
		v.Lead += " One thing on this computer did not work: " + Words(after) + "."
		v.ShowLog = true
	}
	return v
}

func notPreparedVerdict(done []Stage, failed Stage, err error) Verdict {
	return Verdict{
		Title: "The tablet could not be prepared", ShowLog: true, Results: stageResults(done, failed, err),
		Lead: "The tablet's own screen was not touched.",
	}
}

func putBackVerdict(done []Stage, failed Stage, err, back error) Verdict {
	v := Verdict{Title: "The tablet could not be prepared", ShowLog: true, Results: stageResults(done, failed, err)}
	if back == nil {
		v.Lead = "The normal reMarkable screen is back and running."
		v.Results = append(v.Results, Result{Name: string(StageStock), OK: true})
		return v
	}
	v.Lead = "InkFoundry could not see that the normal screen is back. Restart the tablet, then connect the cable and try again."
	v.Results = append(v.Results, Result{Name: string(StageStock), Words: Words(back)})
	return v
}

func notStartedVerdict(err, back error) Verdict {
	v := putBackVerdict(nil, StageStart, err, back)
	v.Title = "AppLoad did not start"
	return v
}

func startedVerdict() Verdict {
	return Verdict{Good: true, Title: "AppLoad is running", Lead: "It is in the menu at the top left of My files."}
}

func removedWords(err error) string {
	if err == nil {
		return "removed"
	}
	return Words(err)
}

func removedVerdict(results []Result, notes bool) Verdict {
	v, missed := counted(results)
	v.Lead = "Your notes, your settings and what was saved are still on the tablet."
	if notes {
		v.Lead = "Your notes, your settings and all that was saved for what was removed were deleted as well."
	}
	switch {
	case len(results) == 1 && missed == 1:
		v.Title, v.Lead = results[0].Name+" was not removed", sentence(results[0].Words)
	case len(results) == 1:
		v.Title = results[0].Name + " was removed"
	case missed == 0:
		v.Title = fmt.Sprintf("%d apps were removed", len(results))
	case missed == len(results):
		v.Title, v.Lead = "Nothing was removed", "All the apps are still on the tablet."
	default:
		v.Title = partly(missed, len(results), "removed")
	}
	return v
}

func putBackAllVerdict(err error) Verdict {
	if err != nil {
		return Verdict{Title: "The tablet was not put back completely", Lead: sentence(Words(err)) + " You can try again.", ShowLog: true}
	}
	return Verdict{
		Good: true, Title: "The apps, AppLoad and xovi were removed",
		Lead: "The normal reMarkable screen is running. Your notes and settings are still there, with what the apps have saved. So are developer mode, access over Wi-Fi and this computer's key.",
	}
}
