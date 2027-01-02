//go:build !dot && !spot && !panel

package layout

import (
	"errors"
	"testing"
)

func TestX04GFactoryMACChecksBothRecords(t *testing.T) {
	addr := [6]byte{0x02, 0x24, 0x82, 0x10, 0x20, 0x30}
	for _, tt := range []struct {
		name    string
		primary [6]byte
		mirror  [6]byte
		err     error
		ok      bool
	}{
		{"matching", addr, addr, nil, true},
		{"different", addr, [6]byte{0x02, 1}, nil, false},
		{"missing", addr, addr, errors.New("missing mirror"), false},
		{"zero", [6]byte{}, [6]byte{}, nil, false},
		{"multicast", [6]byte{0x01, 2}, [6]byte{0x01, 2}, nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := x04gFactoryMAC(func(path string, off int64) ([6]byte, error) {
				switch {
				case path == "/dev/mmcblk0p2" && off == 131206:
					return tt.primary, nil
				case path == "/dev/mmcblk0p20" && off == 208900:
					return tt.mirror, tt.err
				case path == "/dev/mmcblk0p2" && off == 131246, path == "/dev/mmcblk0p20" && off == 200708:
					return [6]byte{}, nil
				default:
					t.Fatalf("unexpected factory address location: %s at %d", path, off)
					return [6]byte{}, nil
				}
			})
			if ok != tt.ok || (ok && got != "02:24:82:10:20:30") || (!ok && got != "") {
				t.Fatalf("got %q, %v", got, ok)
			}
		})
	}
}

// A unit with a longer build name in nvram: the first pair reads other data, the second the address.
func TestX04GFactoryMACSecondRecords(t *testing.T) {
	addr := [6]byte{0x02, 0x24, 0x82, 0x10, 0x20, 0x30}
	records := map[int64][6]byte{
		131206: {0x02, 0x11, 0x22, 0x33, 0x44, 0x55},
		208900: {0x04, 0x66, 0x77, 0x88, 0x99, 0xaa},
		131246: addr,
		200708: addr,
	}
	read := func(_ string, off int64) ([6]byte, error) { return records[off], nil }
	if got, ok := x04gFactoryMAC(read); !ok || got != "02:24:82:10:20:30" {
		t.Fatalf("got %q, %v", got, ok)
	}
	records[200708] = [6]byte{0x02, 1}
	if got, ok := x04gFactoryMAC(read); ok {
		t.Fatalf("records that differ gave %q", got)
	}
}
