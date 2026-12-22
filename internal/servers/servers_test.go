package servers

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	ok := map[string]Server{
		"root@ks1.example.net": {User: "root", Host: "ks1.example.net"},
		"muhli@51.68.1.2:2222": {User: "muhli", Host: "51.68.1.2", Port: 2222},
		"a_b@[2001:db8::1]:22": {User: "a_b", Host: "2001:db8::1", Port: 22},
		" deploy@host-2 ":      {User: "deploy", Host: "host-2"},
	}
	for in, want := range ok {
		got, err := Parse(in)
		if err != nil || got.User != want.User || got.Host != want.Host || got.Port != want.Port {
			t.Errorf("%q: %+v %v", in, got, err)
		}
	}
	for _, bad := range []string{"host", "@host", "-oProxyCommand=x@host", "root@-oProxyCommand=calc", "root@host;rm", "root@ho st", "root@host:0", "root@host:99999", "ro ot@host", "root@[::1", "root@$(x)"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestSSHArgsAndQuote(t *testing.T) {
	s := Server{User: "root", Host: "ks1", Port: 2222}
	got := Quote(SSHArgs(s, AptUpgrade))
	want := `-p 2222 -t root@ks1 "sudo apt update && sudo apt upgrade"`
	if got != want {
		t.Fatalf("%s", got)
	}
	if c := AptUpgrade + Pause; strings.ContainsAny(c, ";\"") {
		t.Fatal("remote command must not contain ; or double quotes:", c)
	}
	if got := Quote(SSHArgs(Server{User: "a", Host: "h"}, "")); got != "a@h" {
		t.Fatal(got)
	}
	if q := Quote([]string{`a "b" \c\`}); q != `"a \"b\" \c\\"` {
		t.Fatal(q)
	}
	if d := (Server{User: "u", Host: "2001:db8::1", Port: 2222}).Dest(); !strings.Contains(d, "[2001:db8::1]:2222") {
		t.Fatal(d)
	}
}
