//go:build !dot && !panel

package touch

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The Mi Smart Clock's tlsc6x controller can stick reporting a finger that is not there, about 120
// times a second and beyond the panel's edge, and it then sees no real finger until its driver is
// bound again. Seen on a unit on 2026-12-31: taps stopped from boot, and unbinding and binding the
// driver brought them back without restarting the daemon. A stuck contact sends no new events, so
// the controller's interrupt count is what gives it away.
const (
	stuckDriver = "/sys/bus/i2c/drivers/tlsc6x"
	stuckIRQ    = "tlsc6x_tpd_irq"
	stuckEvery  = 5 * time.Second
	stuckRate   = 50               // interrupts a second; a stuck controller makes about 120
	stuckFor    = time.Minute      // longer than anybody keeps a finger on a clock
	stuckAgain  = 10 * time.Minute // the least time between resets
)

// stuckWatch decides from the interrupt count when the controller needs resetting.
type stuckWatch struct {
	count uint64
	at    time.Time
	since time.Time // when the flood began; zero while there is none
	reset time.Time // the last reset
}

// look takes the count as it is now and reports whether to reset.
func (w *stuckWatch) look(now time.Time, count uint64) bool {
	prev, at := w.count, w.at
	w.count, w.at = count, now
	// The count can fall: /proc/interrupts leaves out a core that is offline.
	if at.IsZero() || count < prev || float64(count-prev) <= stuckRate*now.Sub(at).Seconds() {
		w.since = time.Time{}
		return false
	}
	if w.since.IsZero() {
		w.since = at
	}
	if now.Sub(w.since) < stuckFor || !w.reset.IsZero() && now.Sub(w.reset) < stuckAgain {
		return false
	}
	w.since, w.reset = time.Time{}, now
	return true
}

// irqCount adds up every core's count on the line of /proc/interrupts that name ends.
func irqCount(interrupts, name string) (uint64, bool) {
	for _, line := range strings.Split(interrupts, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || f[len(f)-1] != name {
			continue
		}
		var sum uint64
		for _, v := range f[1:] {
			n, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				break
			}
			sum += n
		}
		return sum, true
	}
	return 0, false
}

// rebind unbinds and binds every device on the driver in dir, waiting pause between the two.
func rebind(dir string, pause time.Duration) error {
	// A bound device is a link named bus-address, such as 2-002e.
	devices, err := filepath.Glob(filepath.Join(dir, "*-00*"))
	if err != nil {
		return err
	}
	if len(devices) == 0 {
		return os.ErrNotExist
	}
	for _, d := range devices {
		id := []byte(filepath.Base(d))
		if err := os.WriteFile(filepath.Join(dir, "unbind"), id, 0o200); err != nil {
			return err
		}
		time.Sleep(pause)
		if err := os.WriteFile(filepath.Join(dir, "bind"), id, 0o200); err != nil {
			return err
		}
	}
	return nil
}

// watchStuck resets the Mi Smart Clock's controller when it sticks, until ctx ends.
func watchStuck(ctx context.Context) {
	t := time.NewTicker(stuckEvery)
	defer t.Stop()
	var w stuckWatch
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			b, err := os.ReadFile("/proc/interrupts")
			if err != nil {
				continue
			}
			n, ok := irqCount(string(b), stuckIRQ)
			if !ok || !w.look(now, n) {
				continue
			}
			slog.Warn("touch: the controller is stuck, binding its driver again")
			if err := rebind(stuckDriver, 2*time.Second); err != nil {
				slog.Error("touch: could not reset the controller", "err", err)
			}
		}
	}
}
