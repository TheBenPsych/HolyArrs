//go:build !linux

package tower

// disksOf: only Unraid (Linux) knows which drive a folder is on.
func disksOf(string) []string { return nil }
