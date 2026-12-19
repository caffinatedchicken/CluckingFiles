//go:build !windows

package ops

import "errors"

func mklinkJ(string, string) (string, error) { return "", errors.New("windows only") }
