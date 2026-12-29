package application_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"inkfoundry/internal/application"
)

func TestAProblemIsSaidByItsKind(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		err   error
		title string
		says  string
		log   bool
	}{
		{errors.New("the disk is full"), "That did not work", "The disk is full.", true},
		{fmt.Errorf("read the apps: %w", application.ErrLost), "The tablet has gone quiet", "Wake it with its power button.", true},
		{application.ErrNoAnswer, "The tablet has gone quiet", "check both ends", true},
		{
			application.Untested{Software: "3.30.0.1", Covered: []string{"3.28", "3.29"}},
			"This tablet's software is not covered yet", "runs 3.30.0.1. InkFoundry has been tested with 3.28, 3.29 only", false,
		},
	} {
		v := application.Problem(c.err)
		same(t, "the title", v.Title, c.title)
		same(t, "whether the log is named", v.ShowLog, c.log)
		same(t, "whether it is good", v.Good, false)
		if !strings.Contains(v.Lead, c.says) {
			t.Errorf("%q does not say %q", v.Lead, c.says)
		}
	}
}

func TestASizeIsRoundedForReading(t *testing.T) {
	t.Parallel()
	const mb = 1_000_000
	for size, want := range map[int64]string{1: "1 MB", 40 * mb: "40 MB", 40*mb + 1: "41 MB", 9_999 * mb: "9999 MB", 45_700 * mb: "45 GB"} {
		same(t, "the size", application.Size(size), want)
	}
	for size, want := range map[int64]string{0: "0 MB", 40*mb - 1: "39 MB", 45_700 * mb: "45 GB"} {
		same(t, "what is free", application.Spare(size), want)
	}
	same(t, "little room", application.IsLittle(500*mb-1), true)
	same(t, "enough room", application.IsLittle(500*mb), false)
	for size, want := range map[int64]string{0: "less than 1 MB", mb - 1: "less than 1 MB", mb: "1 MB", 161 * mb: "161 MB"} {
		same(t, "what is taken", application.Taken(size), want)
	}
}
