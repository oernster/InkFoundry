package tablets

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"inkfoundry/internal/application"
)

func TestTheRecordComesBack(t *testing.T) {
	t.Parallel()
	s := Store{Path: filepath.Join(t.TempDir(), "tablets.json")}
	if known, err := s.Load(); err != nil || len(known) != 0 {
		t.Fatalf("no file gave %v, %v", known, err)
	}
	want := []application.Known{{Identity: "SHA256:one", Address: "192.168.1.50", PreparedFor: "3.29.1.0"}, {Identity: "SHA256:two"}}
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load(); err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestADamagedRecordSaysWhatToDo(t *testing.T) {
	t.Parallel()
	s := Store{Path: filepath.Join(t.TempDir(), "tablets.json")}
	if err := os.WriteFile(s.Path, []byte("[{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); err == nil || !strings.Contains(err.Error(), s.Path) {
		t.Errorf("the file is not named: %v", err)
	}
}
