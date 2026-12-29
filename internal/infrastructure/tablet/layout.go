package tablet

import (
	"path"
	"strconv"
	"strings"
)

// layout is where things are on a tablet. Tests lay one out in a folder of their own.
type layout struct {
	home      string // the user's home, on the partition with room
	work      string // InkFoundry's own folder in memory; a restart empties it
	etc       string
	proc      string
	power     string
	runUnits  string // systemd's units that last until a restart
	osRelease string
	xochitl   string // the interface's program
	preload   string // what the table is made with
	// tick is the seconds between the steps' own looks; tableLooks and watchLooks are how
	// many they take.
	tick                   string
	tableLooks, watchLooks int
}

func paperPro() layout {
	const home = "/home/root"
	return layout{
		home: home, work: "/tmp/inkfoundry", etc: "/etc", proc: "/proc", power: "/sys/power",
		runUnits: "/run/systemd/system", osRelease: "/etc/os-release", xochitl: "/usr/bin/xochitl",
		preload: home + "/xovi/xovi.so",
		tick:    "1", tableLooks: 150, watchLooks: 20,
	}
}

func (l layout) xovi(names ...string) string {
	return path.Join(append([]string{l.home, "xovi"}, names...)...)
}

// apps is AppLoad's folder of apps; held is where an app waits before it takes its place
// there. Both are on one partition, so a move from one to the other copies nothing.
func (l layout) apps(names ...string) string {
	return path.Join(append([]string{l.xovi("exthome", "appload")}, names...)...)
}
func (l layout) held(names ...string) string {
	return path.Join(append([]string{l.home, ".inkfoundry"}, names...)...)
}

// notes is where the apps keep the user's notes and settings; saved is what they fetched and kept.
func (l layout) notes(names ...string) string {
	return path.Join(append([]string{l.home, ".config"}, names...)...)
}
func (l layout) saved(names ...string) string {
	return path.Join(append([]string{l.home, ".cache"}, names...)...)
}
func (l layout) settings(id string) string { return l.notes(id, "settings.json") }
func (l layout) keys() string              { return path.Join(l.home, ".ssh", "authorized_keys") }

// header names the folders for steps.sh.
func (l layout) header() string {
	var b strings.Builder
	b.WriteString("#!/bin/bash\n")
	for _, v := range [][2]string{
		{"HOME_DIR", l.home}, {"WORK", l.work}, {"ETC", l.etc}, {"PROC", l.proc}, {"POWER", l.power},
		{"RUN_UNITS", l.runUnits}, {"XOCHITL", l.xochitl}, {"TABLE_PRELOAD", l.preload}, {"TICK", l.tick},
		{"TABLE_LOOKS", strconv.Itoa(l.tableLooks)}, {"WATCH_LOOKS", strconv.Itoa(l.watchLooks)},
	} {
		b.WriteString(v[0] + "=" + quote(v[1]) + "\n")
	}
	return b.String()
}

// quote makes a word safe for the tablet's shell.
func quote(word string) string { return "'" + strings.ReplaceAll(word, "'", `'\''`) + "'" }

// fill puts quoted words in the place of each {name} of a command.
func fill(command string, words ...string) string {
	pairs := make([]string, 0, len(words))
	for i := 0; i < len(words); i += 2 {
		pairs = append(pairs, "{"+words[i]+"}", quote(words[i+1]))
	}
	return strings.NewReplacer(pairs...).Replace(command)
}
