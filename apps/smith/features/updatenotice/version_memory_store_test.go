package updatenotice

import (
	"strings"
	"testing"
	"time"
)

// smith update installs a version and says so: the next run must not announce
// the same update again, which looked as if the update needed a second run.
func TestAnUpdateSmithInstalledIsNotAnnouncedOnTheNextRun(t *testing.T) {
	home := t.TempDir()
	update(home, func(m *memory) { m.LastVersion = "3.11.1" })
	Updated(home, "3.12.0")
	p := Start(Options{Home: home, Version: "3.12.0", NoCheck: true, Now: func() time.Time { return time.Unix(0, 0) }})
	for _, line := range p.Lines() {
		if strings.Contains(line, "smith updated") {
			t.Fatalf("announced again: %q", line)
		}
	}
}
