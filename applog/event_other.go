//go:build !windows

package applog

// The Event Log exists only on Windows; elsewhere the sink does nothing.
func report(source string, typ, category uint16, id uint32, text string) error { return nil }
