package tablet

import (
	"testing"
)

// TestOtherKeysStay is FR-021.
func TestOtherKeysStay(t *testing.T) {
	t.Parallel()
	const others = "# a remark\nssh-rsa AAAA one's own $HOME\n\nssh-ed25519 BBBB another"
	key := newKey(t)
	for name, before := range map[string]string{"with a last line's end": others + "\n", "without": others, "none": ""} {
		w := newWorld(t)
		if before != "" {
			w.put("home/.ssh/authorized_keys", before)
		}
		tablet := w.open()
		for range 2 {
			must(t, tablet.AddKey(t.Context(), key.Public))
		}
		want := key.Public + "\n"
		if before != "" {
			want = others + "\n" + want
		}
		same(t, name+", the key added twice", w.read("home/.ssh/authorized_keys"), want)

		proved, err := w.dialer.WithKey(t.Context(), "tablet", w.identity(), key)
		must(t, err)
		proved.Close()

		for range 2 {
			must(t, tablet.RemoveKey(t.Context(), key.Public))
		}
		want = ""
		if before != "" {
			want = others + "\n"
		}
		same(t, name+", the key removed twice", w.read("home/.ssh/authorized_keys"), want)
	}
	w := newWorld(t)
	must(t, w.open().RemoveKey(t.Context(), key.Public))
	same(t, "a list made for nothing", w.has("home/.ssh/authorized_keys"), false)
}
