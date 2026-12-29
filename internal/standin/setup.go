package standin

import (
	"context"
	"sync"

	"inkfoundry/internal/application"
)

// Computer is a computer that setup changes. Its steps fail by name, as Fail says.
type Computer struct {
	mu  sync.Mutex
	Now application.Present
	// Open is true while an InkFoundry is open; Busy is one that does not close when asked.
	IsOpen, Busy bool
	Fail         map[string]error
	// Done is what was done to it, in order.
	Done []string
}

func (c *Computer) do(what string, change func()) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.Fail[what]; err != nil {
		return err
	}
	c.Done = append(c.Done, what)
	if change != nil {
		change()
	}
	return nil
}

// Set changes it from outside while a visit goes on.
func (c *Computer) Set(change func(*Computer)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	change(c)
}

// Journal is what was done to it so far, less the looks.
func (c *Computer) Journal() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var changes []string
	for _, what := range c.Done {
		if what != "Look" && what != "Running" {
			changes = append(changes, what)
		}
	}
	return changes
}

// Look tells how InkFoundry stands.
func (c *Computer) Look() (now application.Present, err error) {
	err = c.do("Look", func() { now = c.Now })
	return now, err
}

// Running tells whether one is open.
func (c *Computer) Running() (open bool, err error) {
	err = c.do("Running", func() { open = c.IsOpen })
	return open, err
}

// AskToClose closes one that is not busy.
func (c *Computer) AskToClose(context.Context) error {
	stays := false
	err := c.do("AskToClose", func() {
		c.IsOpen = c.Busy
		stays = c.Busy
	})
	if stays {
		return application.ErrStaysOpen
	}
	return err
}

// PutProgram notes that the program is there.
func (c *Computer) PutProgram() error { return c.do("PutProgram", nil) }

// KeepSetup notes that setup's copy is there.
func (c *Computer) KeepSetup() error { return c.do("KeepSetup", nil) }

// Enter lists the version.
func (c *Computer) Enter(version string) error {
	return c.do("Enter", func() { c.Now.Version = version })
}

// Strike lists none.
func (c *Computer) Strike() error { return c.do("Strike", func() { c.Now.Version = "" }) }

// SetExtras notes the shortcuts.
func (c *Computer) SetExtras(want application.Extras) error {
	return c.do("SetExtras", func() { c.Now.Extras = want })
}

// Open notes that InkFoundry was opened.
func (c *Computer) Open(context.Context) error { return c.do("Open", nil) }

// DeleteProgram notes that the program went.
func (c *Computer) DeleteProgram() error { return c.do("DeleteProgram", nil) }

// DeleteData notes that what it knew went.
func (c *Computer) DeleteData() error { return c.do("DeleteData", nil) }
