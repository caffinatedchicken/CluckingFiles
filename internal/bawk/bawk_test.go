package bawk

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	for exe, want := range map[string]AppKind{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`: Chromium,
		`C:\x\MSEDGE.EXE`: Chromium,
		`C:\Users\u\AppData\Local\Discord\app-1.0.9\Discord.exe`: Discord,
		`C:\Users\u\AppData\Local\Discord\Update.exe`:            Discord,
		`C:\x\Update.exe`:  Unknown,
		`C:\x\Spotify.exe`: Electron,
		`C:\x\firefox.exe`: Firefox,
		`C:\x\notepad.exe`: Unknown,
	} {
		if got := Classify(exe); got != want {
			t.Errorf("%s: %d want %d", exe, got, want)
		}
	}
}

func TestParseEndpoint(t *testing.T) {
	ok := map[string]string{"3686": "127.0.0.1:3686", "127.0.0.1:3687": "127.0.0.1:3687", "[::1]:4000": "[::1]:4000", " 127.0.0.2:9 ": "127.0.0.2:9"}
	for in, want := range ok {
		if got, err := ParseEndpoint(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, bad := range []string{"10.0.0.5:3686", "example.com:3686", "127.0.0.1:0", "127.0.0.1:70000", "abc", ""} {
		if _, err := ParseEndpoint(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestBuild(t *testing.T) {
	s, err := Build(`C:\b\chrome.exe`, "127.0.0.1:3686")
	if err != nil || !strings.Contains(s.Args, "--proxy-server=socks5://127.0.0.1:3686") || !strings.Contains(s.Args, "disable_non_proxied_udp") || s.BoundExe != `C:\b\chrome.exe` {
		t.Fatalf("%+v %v", s, err)
	}
	d := t.TempDir()
	app := filepath.Join(d, "Discord", "app-1.0.9")
	os.MkdirAll(app, 0o777)
	os.WriteFile(filepath.Join(d, "Discord", "Update.exe"), nil, 0o666)
	s, err = Build(filepath.Join(app, "Discord.exe"), "127.0.0.1:3687")
	if err != nil || filepath.Base(s.Target) != "Update.exe" || !strings.HasPrefix(s.Args, "--processStart Discord.exe --process-start-args \"--proxy-server=socks5://127.0.0.1:3687") {
		t.Fatalf("discord: %+v %v", s, err)
	}
	if _, err := Build(`C:\f\firefox.exe`, "127.0.0.1:1"); err == nil || IsUnknown(err) {
		t.Fatal("firefox must explain, not be unknown")
	}
	if _, err := Build(`C:\n\notepad.exe`, "127.0.0.1:1"); !IsUnknown(err) {
		t.Fatal("unknown not reported")
	}
}

func TestStatus(t *testing.T) {
	line := `{"v":1,"ok":true,"stage":"E","status":{"serviceVersion":"0.3.0-rc.2","canary":{"apps":[` +
		`{"path":"C:\\b\\chrome.exe","kind":"proxy","endpoint":"127.0.0.1:3686","expected":4,"present":4},` +
		`{"path":"C:\\m\\MANTRA.exe","kind":"proxy","endpoint":"127.0.0.1:3687","expected":4,"present":4,"identityChanged":true},` +
		`{"path":"C:\\x\\bad.exe","expected":2,"present":1}]},"errors":[]}}`
	s, err := ParseStatus([]byte(line))
	if err != nil || !s.OK {
		t.Fatal(err)
	}
	b, bl, at := s.Summary()
	if b != 2 || bl != 1 || at != 2 {
		t.Fatalf("%d %d %d", b, bl, at)
	}
	if a, ok := s.BindingFor(`c:\B\CHROME.EXE`); !ok || a.Endpoint != "127.0.0.1:3686" {
		t.Fatal("binding lookup")
	}
	empty, _ := ParseStatus([]byte(`{"v":1,"ok":true,"stage":"E","status":{"serviceVersion":"x"}}`))
	if b, bl, at := empty.Summary(); b+bl+at != 0 || len(empty.Apps()) != 0 {
		t.Fatal("empty")
	}
}
