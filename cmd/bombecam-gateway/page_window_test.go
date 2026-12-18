package main

import "testing"

func TestIsBombeCamPageWindow(t *testing.T) {
	const chromium, firefox = "Chrome_WidgetWin_1", "MozillaWindowClass"
	for _, tc := range []struct {
		title, class string
		want         bool
	}{
		{"Osaio Local - Google Chrome", chromium, true},
		{"Osaio Local and 3 more pages - Profile 1 - Microsoft​ Edge", chromium, true},
		{"Osaio Local — Mozilla Firefox", firefox, true},
		{"Use with Frigate and Home Assistant · Osaio Local - Google Chrome", chromium, true},
		{"Osaio Local", chromium, true},
		// not an Osaio Local page, or not a browser
		{"Osaio Local has shut down - Google Chrome", chromium, false},
		{"BombeCam-main - GitHub - Google Chrome", chromium, false},
		{"Inbox - Gmail - Google Chrome", chromium, false},
		{"Osaio Local", "CabinetWClass", false}, // the Osaio Local folder in File Explorer
		{"Osaio Local - Notepad", "Notepad", false},
	} {
		if got := isBombeCamPageWindow(tc.title, tc.class); got != tc.want {
			t.Errorf("%q (%s) = %v, want %v", tc.title, tc.class, got, tc.want)
		}
	}
}
