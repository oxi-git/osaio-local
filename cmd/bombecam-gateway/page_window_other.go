//go:build !windows

package main

// focusOpenPage: Osaio Local opens no browser outside Windows.
func focusOpenPage() bool { return false }
