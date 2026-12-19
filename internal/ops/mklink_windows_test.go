package ops

import "os/exec"

func mklinkJ(link, target string) (string, error) {
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
	return string(out), err
}
