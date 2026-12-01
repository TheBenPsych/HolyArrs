//go:build linux

package tower

import "syscall"

// disksOf asks Unraid's share which drive(s) a folder is on.
func disksOf(p string) []string {
	buf := make([]byte, 512)
	for _, attr := range []string{"system.LOCATIONS", "system.LOCATION", "user.LOCATIONS"} {
		n, err := syscall.Getxattr(p, attr, buf)
		if err == nil && n > 0 {
			if out := parseLocations(buf[:n]); len(out) > 0 {
				return out
			}
		}
	}
	return nil
}
