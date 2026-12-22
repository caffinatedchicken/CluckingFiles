package bawk

import (
	"encoding/json"
	"strings"
)

// ClStatus is the part of CLUCKIFY's read-only status answer that
// CluckingFiles shows. Field names follow CLUCKIFY's pipe protocol (v1).
type ClStatus struct {
	OK     bool   `json:"ok"`
	Error  string `json:"error"`
	Stage  string `json:"stage"`
	Status *struct {
		ServiceVersion string `json:"serviceVersion"`
		Canary         *struct {
			Apps []ClApp `json:"apps"`
		} `json:"canary"`
		Errors []string `json:"errors"`
	} `json:"status"`
}

// ClApp is one app CLUCKIFY blocks or binds to a proxy.
type ClApp struct {
	Path            string `json:"path"`
	Kind            string `json:"kind"` // "" = blocked, "proxy" = bound
	Endpoint        string `json:"endpoint"`
	Expected        int    `json:"expected"`
	Present         int    `json:"present"`
	IdentityChanged bool   `json:"identityChanged"`
}

// ParseStatus reads CLUCKIFY's answer (one JSON line).
func ParseStatus(b []byte) (ClStatus, error) {
	var s ClStatus
	err := json.Unmarshal(b, &s)
	return s, err
}

// Apps returns the apps (empty when there are none).
func (s ClStatus) Apps() []ClApp {
	if s.Status == nil || s.Status.Canary == nil {
		return nil
	}
	return s.Status.Canary.Apps
}

// Summary counts locks: proxy-bound, blocked, and those that need attention
// (identity changed or rules missing).
func (s ClStatus) Summary() (bound, blocked, attention int) {
	for _, a := range s.Apps() {
		if a.Kind == "proxy" {
			bound++
		} else {
			blocked++
		}
		if a.IdentityChanged || a.Present < a.Expected {
			attention++
		}
	}
	return
}

// BindingFor finds how CLUCKIFY handles exe ("" when not at all).
func (s ClStatus) BindingFor(exe string) (ClApp, bool) {
	for _, a := range s.Apps() {
		if strings.EqualFold(a.Path, exe) {
			return a, true
		}
	}
	return ClApp{}, false
}
