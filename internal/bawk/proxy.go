// Package bawk holds CluckingFiles' optional links to other BAWK apps.
// Everything here is read-only towards those apps or creates files the user
// asked for; nothing changes CLUCKIFY's rules.
package bawk

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// AppKind says how an app takes a proxy.
type AppKind int

const (
	Unknown  AppKind = iota
	Chromium         // Chrome, Edge, Brave, Vivaldi, Opera …
	Electron         // Spotify, VS Code, Slack … (Chromium networking inside)
	Discord          // Electron started through Squirrel's Update.exe
	Firefox          // no command-line proxy flag
)

var chromium = map[string]bool{"chrome.exe": true, "msedge.exe": true, "brave.exe": true, "vivaldi.exe": true, "opera.exe": true, "chromium.exe": true, "thorium.exe": true}
var electron = map[string]bool{"spotify.exe": true, "code.exe": true, "slack.exe": true, "obsidian.exe": true, "signal.exe": true, "element.exe": true, "notion.exe": true, "figma.exe": true, "joplin.exe": true}

// Classify looks at the program's file name.
func Classify(exe string) AppKind {
	n := strings.ToLower(base(exe))
	switch {
	case chromium[n]:
		return Chromium
	case n == "discord.exe" || n == "discordptb.exe" || n == "discordcanary.exe":
		return Discord
	case n == "update.exe" && strings.Contains(strings.ToLower(exe), "discord"):
		return Discord
	case electron[n]:
		return Electron
	case n == "firefox.exe" || n == "librewolf.exe" || n == "waterfox.exe":
		return Firefox
	}
	return Unknown
}

// ParseEndpoint accepts "127.0.0.1:3686", "[::1]:3686" or just "3686"
// (= 127.0.0.1). Only loopback addresses: a shortcut must never point an app
// at a proxy on another machine by accident.
func ParseEndpoint(s string) (string, error) {
	s = strings.TrimSpace(s)
	if _, err := strconv.Atoi(s); err == nil {
		s = "127.0.0.1:" + s
	}
	host, port, err := net.SplitHostPort(s)
	if err != nil {
		return "", fmt.Errorf("write it as 127.0.0.1:3686")
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return "", errors.New("only a proxy on this PC (127.0.0.1 or ::1) is allowed")
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return "", errors.New("the port must be 1–65535")
	}
	return net.JoinHostPort(ip.String(), port), nil
}

// Shortcut is what the .lnk will contain.
type Shortcut struct {
	Target, Args, WorkDir, Description string
	BoundExe                           string // the program CLUCKIFY must lock
}

// Build returns the shortcut for exe going through the SOCKS5 proxy at ep.
// Chromium sends host names to a SOCKS5 proxy (DNS is resolved by the proxy),
// and the WebRTC policy stops it from using UDP outside the proxy.
func Build(exe, ep string) (Shortcut, error) {
	proxy := "--proxy-server=socks5://" + ep
	webrtc := "--force-webrtc-ip-handling-policy=disable_non_proxied_udp"
	dir := filepath.Dir(exe)
	switch Classify(exe) {
	case Chromium, Electron:
		return Shortcut{Target: exe, Args: proxy + " " + webrtc, WorkDir: dir, BoundExe: exe}, nil
	case Discord:
		upd, app := exe, "Discord.exe"
		if strings.EqualFold(base(exe), "update.exe") {
			upd = exe
		} else {
			app = base(exe)
			upd = filepath.Join(filepath.Dir(dir), "Update.exe") // app-1.0.x\Discord.exe → ..\Update.exe
		}
		if _, err := os.Stat(upd); err != nil {
			return Shortcut{}, fmt.Errorf("Discord's Update.exe was not found next to the app folder")
		}
		bound := exe
		if strings.EqualFold(base(exe), "update.exe") {
			bound = "" // the real Discord.exe lives in a versioned app-… folder
		}
		return Shortcut{Target: upd, Args: `--processStart ` + app + ` --process-start-args "` + proxy + " " + webrtc + `"`, WorkDir: filepath.Dir(upd), BoundExe: bound}, nil
	case Firefox:
		return Shortcut{}, errors.New("Firefox has no proxy start flag; set the proxy in a separate Firefox profile instead (SOCKS5 + \"Proxy DNS when using SOCKS v5\")")
	}
	return Shortcut{}, errUnknown
}

var errUnknown = errors.New("unknown app")

// IsUnknown tells whether Build refused because the app is not known.
func IsUnknown(err error) bool { return errors.Is(err, errUnknown) }

// BuildAnyway makes the generic Chromium-style shortcut for an unknown app,
// after the user has been told it may not understand the flag.
func BuildAnyway(exe, ep string) Shortcut {
	return Shortcut{Target: exe, Args: "--proxy-server=socks5://" + ep + " --force-webrtc-ip-handling-policy=disable_non_proxied_udp", WorkDir: filepath.Dir(exe), BoundExe: exe}
}

// base is the file name after the last \ or / (works for Windows paths on
// any system, so the tests run everywhere).
func base(p string) string {
	if i := strings.LastIndexAny(p, `\/`); i >= 0 {
		return p[i+1:]
	}
	return p
}
