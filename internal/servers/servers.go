// Package servers keeps SSH server bookmarks and builds the arguments for
// Windows' own ssh.exe. CluckingFiles never sees or stores a password and
// opens no connection itself – ssh.exe does, in a terminal the user sees.
package servers

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Server is one SSH bookmark.
type Server struct {
	Name string `json:"name"`
	User string `json:"user"`
	Host string `json:"host"`
	Port int    `json:"port,omitempty"` // 0 = 22
}

// Parse reads "user@host", "user@host:2222" or "user@[2001:db8::1]:2222".
// Names are checked strictly so nothing can be smuggled to ssh.exe as an
// option (no leading "-", no spaces, no shell characters).
func Parse(dest string) (Server, error) {
	var s Server
	dest = strings.TrimSpace(dest)
	at := strings.LastIndexByte(dest, '@')
	if at <= 0 {
		return s, errors.New("write it as user@host or user@host:port")
	}
	s.User, dest = dest[:at], dest[at+1:]
	if strings.HasPrefix(dest, "[") {
		end := strings.IndexByte(dest, ']')
		if end < 0 {
			return s, errors.New("missing ] in an IPv6 address")
		}
		s.Host, dest = dest[1:end], dest[end+1:]
		if dest != "" && !strings.HasPrefix(dest, ":") {
			return s, errors.New("unexpected text after ]")
		}
		dest = strings.TrimPrefix(dest, ":")
	} else if i := strings.LastIndexByte(dest, ':'); i >= 0 {
		s.Host, dest = dest[:i], dest[i+1:]
	} else {
		s.Host, dest = dest, ""
	}
	if dest != "" {
		p, err := strconv.Atoi(dest)
		if err != nil || p < 1 || p > 65535 {
			return s, errors.New("the port must be 1–65535")
		}
		s.Port = p
	}
	if !safeName(s.User, false) {
		return s, errors.New("the user name may only contain letters, digits, . _ -")
	}
	if !safeName(s.Host, true) {
		return s, errors.New("the host may only contain letters, digits, . - (and : inside [ ] for IPv6)")
	}
	return s, nil
}

func safeName(v string, host bool) bool {
	if v == "" || v[0] == '-' || v[0] == '.' || len(v) > 253 {
		return false
	}
	for _, r := range v {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-':
		case r == '_' && !host:
		case r == ':' && host:
		default:
			return false
		}
	}
	return true
}

// Dest is the "user@host:port" text shown to the user.
func (s Server) Dest() string {
	h := s.Host
	if strings.Contains(h, ":") {
		h = "[" + h + "]"
	}
	if s.Port != 0 && s.Port != 22 {
		return fmt.Sprintf("%s@%s:%d", s.User, h, s.Port)
	}
	return s.User + "@" + h
}

// AptUpgrade is the maintenance command offered in the menu. sudo asks for
// the password and apt asks before upgrading – both in the visible terminal.
const AptUpgrade = "sudo apt update && sudo apt upgrade"

// Pause keeps the terminal open after a command so its output can be read,
// also when the command failed. It uses no ";" (Windows Terminal would split
// on it) and no double quotes (they would need escaping twice).
const Pause = ` || true && echo && read -rp 'Done - press Enter to close '`

// SSHArgs returns the arguments for ssh.exe. With a command, -t gives it a
// terminal so sudo and apt can ask their questions.
func SSHArgs(s Server, command string) []string {
	args := []string{}
	if s.Port != 0 && s.Port != 22 {
		args = append(args, "-p", strconv.Itoa(s.Port))
	}
	if command != "" {
		args = append(args, "-t")
	}
	args = append(args, s.User+"@"+s.Host)
	if command != "" {
		args = append(args, command)
	}
	return args
}

// Quote joins arguments for a Windows command line (CommandLineToArgvW rules).
func Quote(args []string) string {
	var b strings.Builder
	for i, a := range args {
		if i > 0 {
			b.WriteByte(' ')
		}
		if a != "" && !strings.ContainsAny(a, " \t\"") {
			b.WriteString(a)
			continue
		}
		b.WriteByte('"')
		slashes := 0
		for _, r := range a {
			switch r {
			case '\\':
				slashes++
				continue
			case '"':
				b.WriteString(strings.Repeat(`\`, slashes*2+1))
			default:
				b.WriteString(strings.Repeat(`\`, slashes))
			}
			slashes = 0
			b.WriteRune(r)
		}
		b.WriteString(strings.Repeat(`\`, slashes*2))
		b.WriteByte('"')
	}
	return b.String()
}
