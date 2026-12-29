package bridge

import (
	"testing"

	"inkfoundry/internal/window"
)

func TestOnlyWebPagesAreOpened(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"", "file:///C:/Windows/notepad.exe", "http://example.com", "https://", "calc.exe", "javascript:alert(1)"} {
		if (&Window{}).Browse(address) == nil {
			t.Errorf("%q was opened", address)
		}
	}
}

func TestAVisitThatHasNotBegunMayClose(t *testing.T) {
	t.Parallel()
	w := Window{Session: window.NewSetup(window.SetupParts{})}
	if w.beforeClose(t.Context()) {
		t.Error("the window would not close")
	}
	if !w.Page().Scene().Setup {
		t.Error("the page is not told that it is in setup")
	}
}
