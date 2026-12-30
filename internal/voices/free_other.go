//go:build !linux

package voices

func freeBytes(string) (int64, bool) { return 0, false }
