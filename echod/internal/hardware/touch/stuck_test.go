//go:build !dot && !panel

package touch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// feed runs the watch for d at rate interrupts a second and returns how often it asked for a reset.
func feed(w *stuckWatch, now *time.Time, count *uint64, rate uint64, d time.Duration) (resets int) {
	for end := now.Add(d); now.Before(end); {
		*now = now.Add(stuckEvery)
		*count += rate * uint64(stuckEvery.Seconds())
		if w.look(*now, *count) {
			resets++
		}
	}
	return resets
}

func TestStuckWatch(t *testing.T) {
	var w stuckWatch
	now, count := time.Unix(1000, 0), uint64(4_000_000)
	w.look(now, count)

	if n := feed(&w, &now, &count, 0, time.Hour); n != 0 {
		t.Fatalf("an idle panel was reset %d times", n)
	}
	// A long drag, shorter than a stuck contact.
	if n := feed(&w, &now, &count, 120, stuckFor-stuckEvery); n != 0 {
		t.Fatalf("a finger short of stuckFor was reset %d times", n)
	}
	feed(&w, &now, &count, 0, stuckEvery)
	if n := feed(&w, &now, &count, 120, stuckFor); n != 1 {
		t.Fatalf("a stuck controller was reset %d times, want 1", n)
	}
	if n := feed(&w, &now, &count, 120, stuckAgain-stuckEvery); n != 0 {
		t.Fatalf("reset again %d times within stuckAgain", n)
	}
	if n := feed(&w, &now, &count, 120, stuckEvery); n != 1 {
		t.Fatalf("still stuck after stuckAgain: %d resets, want 1", n)
	}
	// A core going offline takes its count away.
	now = now.Add(stuckEvery)
	if w.look(now, 10) {
		t.Fatal("a falling count asked for a reset")
	}
}

func TestIRQCount(t *testing.T) {
	const in = `           CPU0       CPU1
 51:          7          0   mt-eint  17 Edge      other
 52:    5598101          4          0          0   mt-eint  18 Edge      tlsc6x_tpd_irq
`
	if n, ok := irqCount(in, stuckIRQ); !ok || n != 5598105 {
		t.Fatalf("irqCount = %d, %v", n, ok)
	}
	if _, ok := irqCount(in, "absent"); ok {
		t.Fatal("found an interrupt that is not there")
	}
}

func TestRebind(t *testing.T) {
	dir := t.TempDir()
	if err := rebind(dir, 0); err == nil {
		t.Fatal("no device, no error")
	}
	if err := os.Mkdir(filepath.Join(dir, "2-002e"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := rebind(dir, 0); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"unbind", "bind"} {
		if err := os.Chmod(filepath.Join(dir, name), 0o600); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(b) != "2-002e" {
			t.Fatalf("%s = %q, %v", name, b, err)
		}
	}
}
