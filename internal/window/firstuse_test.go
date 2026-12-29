package window

import (
	"strings"
	"testing"

	"inkfoundry/internal/domain"
	"inkfoundry/internal/standin"
)

const million = 1_000_000

// withPlayer adds a game that writes the program which plays for the computer when it first needs it.
func withPlayer(t *testing.T) *visit {
	t.Helper()
	v := returning(t)
	list := published()
	list.Apps = append(list.Apps, domain.App{ID: "sample", Name: "Sample", Line: "A board game", Version: "1.0.0",
		Icon: "data:image/png;base64,iVBORw0=", Package: file("sample/1.0.0", 60*million), Room: 88_800_000, FirstUse: 100_531_200})
	v.session.Catalogue = standin.Catalogue{Published: list}
	return v
}

// TestAnAppThatWritesOnItsFirstUse is FR-140, from the list of apps to More and the question before clearing.
func TestAnAppThatWritesOnItsFirstUse(t *testing.T) {
	t.Parallel()
	v := withPlayer(t)
	v.begin().see("Choose your apps").tick("sample", true).keep("firstuse")
	same(t, "the row", strings.Join(v.row("sample").State, " | "), "89 MB, 190 MB once used | not installed")
	same(t, "the foot", v.now.Note, "1 app: 60 MB to download. The apps themselves take 89 MB, 190 MB once used; 44 GB stay free after that.")

	v = withPlayer(t)
	v.tablet.Give("sample", "1.0.0")
	v.tablet.Takes["sample"] = domain.Footprint{App: 88_800_000, Saved: 4_000, Own: 9_000}
	v.begin().see("Choose your apps").more("sample").see("Sample 1.0.0").offers("Back", "Remove", "Repair").keep("firstusetocome")
	v.says("*Still to come:* 101 MB, which it writes when it first needs it.")

	v = withPlayer(t)
	v.tablet.Give("sample", "1.0.0")
	v.tablet.Takes["sample"] = domain.Footprint{App: 88_800_000, Saved: 100_600_000, Own: 9_000}
	v.begin().see("Choose your apps").more("sample").see("Sample 1.0.0").says("*What it has saved:* 101 MB.")
	if strings.Contains(strings.Join(v.now.Boxes[1].Lines, " "), "Still to come") {
		t.Error("what was written is said to be still to come")
	}
	v.press("Clear what it saved").see("Clear what Sample has saved?").says("wrote for itself", "what you saved", "needs no Wi-Fi").keep("clearwritten")
	v.press("Clear it").see("What Sample had saved was cleared").says("It needs no Wi-Fi for that")
}

// TestARepairAfterTheFirstUse needs room for the app alone: what it wrote is still there.
func TestARepairAfterTheFirstUse(t *testing.T) {
	t.Parallel()
	for saved, title := range map[int64]string{
		100_600_000: "Your apps are on the tablet",
		4_000:       "There is not enough room on the tablet",
	} {
		v := withPlayer(t)
		v.tablet.Free = 200 * million
		v.tablet.Give("sample", "1.0.0")
		v.tablet.Takes["sample"] = domain.Footprint{App: 88_800_000, Saved: saved}
		v.begin().see("Choose your apps").more("sample").see("Sample 1.0.0").press("Repair").see(title)
	}
}

// TestNoRoomForAFirstUse refuses an app that would go in and then not be of use.
func TestNoRoomForAFirstUse(t *testing.T) {
	t.Parallel()
	for free, want := range map[int64]string{
		289_331_200: "1 app: 60 MB to download. The apps themselves take 89 MB, 190 MB once used; 100 MB stay free after that. " +
			"That is little: an app that saves what you read needs room for anything new.",
		289_331_199: "1 app: not enough room on the tablet, 1 MB are missing.",
	} {
		v := withPlayer(t)
		v.tablet.Free = free
		v.begin().see("Choose your apps").tick("sample", true)
		same(t, "the foot", v.now.Note, want)
	}
}
