//go:build !dot && !spot && !panel

package layout

import (
	"net"
	"os"
)

func init() {
	if Board == "x04g" {
		boardIdme = func(name string) (string, bool) {
			if name != "mac_addr" {
				return "", false
			}
			return x04gFactoryMAC(readX04GMACRecord)
		}
	}
}

// x04gMACRecords are the places the six-byte factory address and its mirror are found: nvram (p2) and
// the WIFI file in nvdata (p20). nvram shifts with the length of the build name ahead of the record, and
// where the file lies in nvdata is the unit's own, so there is more than one pair. Match
// tools/linux/x04g-wifi-bringup.sh so network and API identities agree.
var x04gMACRecords = []struct{ nvram, nvdata int64 }{
	{131206, 208900},
	{131246, 200708},
}

// x04gFactoryMAC is the address of the first pair whose two records agree on a plausible one.
func x04gFactoryMAC(read func(string, int64) ([6]byte, error)) (string, bool) {
	for _, at := range x04gMACRecords {
		mac, err := read("/dev/mmcblk0p2", at.nvram)
		if err != nil || mac == [6]byte{} || mac[0]&1 != 0 {
			continue
		}
		mirror, err := read("/dev/mmcblk0p20", at.nvdata)
		if err != nil || mac != mirror {
			continue
		}
		return net.HardwareAddr(mac[:]).String(), true
	}
	return "", false
}

func readX04GMACRecord(path string, offset int64) (mac [6]byte, err error) {
	f, err := os.Open(path)
	if err != nil {
		return mac, err
	}
	defer f.Close()
	_, err = f.ReadAt(mac[:], offset)
	return mac, err
}
