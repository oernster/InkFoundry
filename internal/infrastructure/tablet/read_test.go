package tablet

import (
	"maps"
	"strings"
	"testing"

	"inkfoundry/internal/domain"
)

func TestWhatATabletSays(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	model, err := tablet.Model(t.Context())
	must(t, err)
	same(t, "the model", model, "reMarkable Ferrari")
	version, err := tablet.Software(t.Context())
	must(t, err)
	same(t, "the software", version, software)
	free, err := tablet.FreeRoom(t.Context())
	must(t, err)
	if free <= 0 {
		t.Errorf("the free room is %d", free)
	}
	printed, err := tablet.WiFiAddress(t.Context())
	must(t, err)
	if at, ok := domain.ReadAddress(printed); !ok || at != "192.168.1.50" {
		t.Errorf("the address is %q", at)
	}
	must(t, tablet.AllowWiFi(t.Context()))
	same(t, "access over Wi-Fi", strings.TrimSpace(w.read("wifi")), "on")
}

func TestATabletWithoutItsWireless(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.put("bin/ip", "#!/bin/bash\necho 'Device \"wlan0\" does not exist.' >&2\nexit 1\n")
	printed, err := w.open().WiFiAddress(t.Context())
	must(t, err)
	same(t, "what it prints", printed, "")
}

func TestTheAppsOnTheTablet(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	have, err := tablet.Installed(t.Context())
	must(t, err)
	same(t, "apps on an empty tablet", len(have), 0)
	const apps = "home/xovi/exthome/appload/"
	w.put(apps+"inkgem/external.manifest.json", "{\n  \"id\": \"inkgem\",\n  \"version\": \"1.3.1\"\n}\n")
	w.put(apps+"plain/external.manifest.json", `{"id":"plain"}`)
	w.put(apps+"broken/external.manifest.json", `{"version`)
	w.put(apps+"shims/qtfb-shim.so", "")
	have, err = tablet.Installed(t.Context())
	must(t, err)
	if want := map[string]string{"inkgem": "1.3.1", "plain": "", "broken": ""}; !maps.Equal(have, want) {
		t.Errorf("got %q, want %q", have, want)
	}
}

func TestPreparationAndInterface(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	so, err := tablet.Preparation(t.Context())
	must(t, err)
	same(t, "a fresh tablet", so, domain.Preparation{})
	seen, err := tablet.Interface(t.Context())
	must(t, err)
	same(t, "its interface", seen, domain.Interface{Start: "100@1100", Up: true})

	for _, name := range []string{"xovi.so", "start", "extensions.d/appload.so"} {
		w.put("home/xovi/"+name, "#!/bin/bash\n")
	}
	so, err = tablet.Preparation(t.Context())
	must(t, err)
	same(t, "one without its table", so, domain.Preparation{})
	w.put("home/xovi/exthome/qt-resource-rebuilder/hashtab", "table")
	w.put("home/xovi-autostart/version", software+"\n")
	w.put("proc/100/maps", "/home/root/xovi/xovi.so\n/home/root/xovi/extensions.d/appload.so\n")
	so, err = tablet.Preparation(t.Context())
	must(t, err)
	// The version alone is no autostart: its unit is not there.
	same(t, "one with its table", so, domain.Preparation{Installed: true, Running: true})
	w.put("etc/systemd/system/xovi-autostart.service", "")
	w.put("state", "failed\n")
	so, err = tablet.Preparation(t.Context())
	must(t, err)
	same(t, "one with its autostart", so.AutostartFor, software)
	seen, err = tablet.Interface(t.Context())
	must(t, err)
	same(t, "a failed interface", seen, domain.Interface{Start: "100@1100", AppLoad: true})
}
