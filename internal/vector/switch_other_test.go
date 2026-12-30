//go:build !amd64

package vector

func hasWide() bool { return false }
func setWide(bool)  {}
