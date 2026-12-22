package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
	"github.com/caffinatedchicken/CluckingFiles/internal/ops"
)

// ---- M2: checksums (Ctrl+H) ----

// startGeneric runs work in the background with the status line showing
// progress; Esc cancels (handleKey), closing the window waits for it.
func startGeneric(work func(ctx context.Context, prog *ops.Progress) func(), progress func(*ops.Progress) string) {
	ctx, cancel := context.WithCancel(context.Background())
	prog := &ops.Progress{}
	job.running, job.generic, job.closeAfter, job.cancel, job.prog = true, true, false, cancel, prog
	job.genDone = make(chan func(), 1)
	job.progress = func() string { return progress(prog) }
	go func(done chan func()) { done <- work(ctx, prog) }(job.genDone)
	pSetTimer.Call(mainWnd, copyTimer, 200, 0)
	copyTick()
}

func hashItems(p *pane) {
	defer focusActive()
	if p.path == "" || job.running {
		return
	}
	var files []string
	var total int64
	for _, n := range selectedNames(p) {
		fi, err := os.Lstat(filepath.Join(p.path, n))
		if err == nil && fi.Mode().IsRegular() {
			files = append(files, n)
			total += fi.Size()
		}
	}
	if len(files) == 0 {
		setText(statusLbl, tr("hash.nofiles"))
		return
	}
	dir := p.path
	if len(files) == 1 && ops.IsSumFile(files[0]) {
		sumPath := filepath.Join(dir, files[0])
		startGeneric(func(ctx context.Context, prog *ops.Progress) func() {
			res, bad, err := ops.VerifySumFile(ctx, sumPath, prog)
			return func() { showVerify(files[0], res, bad, err) }
		}, func(prog *ops.Progress) string {
			cur, _ := prog.Current.Load().(string)
			return fmt.Sprintf(tr("hash.verifying"), prog.Files.Load(), listing.Visible(cur))
		})
		return
	}
	startGeneric(func(ctx context.Context, prog *ops.Progress) func() {
		sums := make([]ops.Sums, len(files))
		errs := make([]error, len(files))
		for i, n := range files {
			sums[i], errs[i] = ops.HashFile(ctx, filepath.Join(dir, n), prog)
			if errors.Is(errs[i], ops.ErrCancelled) {
				return func() { setText(statusLbl, tr("hash.cancelled")) }
			}
		}
		return func() { showSums(p, dir, files, sums, errs) }
	}, func(prog *ops.Progress) string {
		pct := 100
		if total > 0 {
			pct = int(prog.Bytes.Load() * 100 / total)
		}
		cur, _ := prog.Current.Load().(string)
		return fmt.Sprintf(tr("hash.progress"), pct, listing.Visible(cur))
	})
}

// siblingCheck looks for name.sha256 / .sha1 / .md5 (and …sum) next to the
// file and compares. Returns "" when there is none.
func siblingCheck(dir, name string, s ops.Sums) string {
	for _, ext := range []string{".sha256", ".sha256sum", ".sha1", ".sha1sum", ".md5", ".md5sum"} {
		f, err := os.Open(filepath.Join(dir, name+ext))
		if err != nil {
			continue
		}
		entries, _, _ := ops.ParseSumFile(f)
		f.Close()
		for _, e := range entries {
			if e.Name == "" || strings.EqualFold(filepath.Base(e.Name), name) {
				if s.Get(e.Algo) == e.Expected {
					return fmt.Sprintf(tr("hash.match"), listing.Visible(name+ext))
				}
				return fmt.Sprintf(tr("hash.nomatch"), listing.Visible(name+ext))
			}
		}
	}
	return ""
}

func showSums(p *pane, dir string, files []string, sums []ops.Sums, errs []error) {
	defer focusActive()
	var b strings.Builder
	var okNames []string
	var okSums []ops.Sums
	if len(files) == 1 {
		if errs[0] != nil {
			msgBox(mainWnd, errText("hash.failed", files[0], errs[0]), tr("hash.title"), mbOK|mbIconWarning)
			return
		}
		s := sums[0]
		fmt.Fprintf(&b, "%s\n\nSHA-256:\n%s\n\nSHA-1:  %s\nMD5:    %s", listing.Visible(files[0]), s.SHA256, s.SHA1, s.MD5)
		if c := siblingCheck(dir, files[0], s); c != "" {
			b.WriteString("\n\n" + c)
		}
		b.WriteString("\n\n" + tr("hash.weak"))
		okNames, okSums = files, sums
	} else {
		for i, n := range files {
			if errs[i] != nil {
				fmt.Fprintf(&b, "%s: %s\n", listing.Visible(n), tr("hash.err"))
				continue
			}
			okNames, okSums = append(okNames, n), append(okSums, sums[i])
			if len(okNames) <= 12 {
				c := siblingCheck(dir, n, sums[i])
				fmt.Fprintf(&b, "%s  %s  %s\n", sums[i].SHA256, listing.Visible(n), c)
			}
		}
		if len(okNames) > 12 {
			fmt.Fprintf(&b, "… (+%d)\n", len(okNames)-12)
		}
	}
	setText(statusLbl, fmt.Sprintf(tr("hash.done"), len(okNames)))
	if len(okNames) == 0 {
		msgBox(mainWnd, b.String(), tr("hash.title"), mbOK|mbIconWarning)
		return
	}
	switch askChoiceW(mainWnd, tr("hash.title"), b.String(), []string{tr("hash.copy"), tr("hash.save"), tr("hash.close")}, 2, 640) {
	case 0:
		var t strings.Builder
		for i, n := range okNames {
			if len(okNames) == 1 {
				t.WriteString(okSums[i].SHA256)
			} else {
				fmt.Fprintf(&t, "%s *%s\r\n", okSums[i].SHA256, n)
			}
		}
		if err := clipText(t.String()); err != nil {
			setText(statusLbl, tr("clip.busy")+" ("+err.Error()+")")
		} else {
			setText(statusLbl, tr("hash.copied"))
		}
	case 1:
		name := "checksums.sha256"
		if len(okNames) == 1 {
			name = okNames[0] + ".sha256"
		}
		if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			name = uniqueFree(dir, name)
		}
		if err := ops.WriteSumFile(filepath.Join(dir, name), okNames, okSums); err != nil {
			msgBox(mainWnd, errText("hash.failed", name, err), tr("hash.title"), mbOK|mbIconWarning)
			return
		}
		navigate(p, p.path, name)
		refreshOthers(p)
		setText(statusLbl, fmt.Sprintf(tr("hash.saved"), listing.Visible(name)))
	}
}

func uniqueFree(dir, name string) string {
	stem, ext := strings.TrimSuffix(name, ".sha256"), ".sha256"
	for k := 2; ; k++ {
		c := fmt.Sprintf("%s (%d)%s", stem, k, ext)
		if _, err := os.Lstat(filepath.Join(dir, c)); err != nil {
			return c
		}
	}
}

func showVerify(sumName string, res []ops.VerifyResult, bad int, err error) {
	defer focusActive()
	if errors.Is(err, ops.ErrCancelled) {
		setText(statusLbl, tr("hash.cancelled"))
		return
	}
	if err != nil {
		msgBox(mainWnd, errText("hash.failed", sumName, err), tr("hash.vtitle"), mbOK|mbIconWarning)
		return
	}
	var ok, mis, miss, skip, er int
	var lines []string
	for _, r := range res {
		mark := ""
		switch r.Status {
		case ops.VerifyOK:
			ok++
			continue
		case ops.VerifyMismatch:
			mis++
			mark = tr("hash.v.mismatch")
		case ops.VerifyMissing:
			miss++
			mark = tr("hash.v.missing")
		case ops.VerifySkipped:
			skip++
			mark = tr("hash.v.skipped")
		default:
			er++
			mark = tr("hash.err")
		}
		if len(lines) < 10 {
			lines = append(lines, "  "+mark+"  "+listing.Visible(r.Name))
		}
	}
	t := fmt.Sprintf(tr("hash.vsummary"), listing.Visible(sumName), ok, len(res))
	if mis+miss+skip+er > 0 {
		t += "\n\n" + strings.Join(lines, "\n")
	}
	if bad > 0 {
		t += "\n\n" + fmt.Sprintf(tr("hash.badlines"), bad)
	}
	if len(res) == 0 {
		t = fmt.Sprintf(tr("hash.vempty"), listing.Visible(sumName))
	}
	icon := uint32(mbIconWarning)
	if mis+miss+er == 0 && len(res) > 0 {
		icon = mbIconInformation
	}
	setText(statusLbl, fmt.Sprintf(tr("hash.vstatus"), ok, len(res)))
	msgBox(mainWnd, t, tr("hash.vtitle"), mbOK|icon)
}

// clipText puts plain text on the clipboard.
func clipText(s string) error {
	u := []uint16{}
	for _, r := range s {
		if r > 0xFFFF {
			r -= 0x10000
			u = append(u, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		} else {
			u = append(u, uint16(r))
		}
	}
	u = append(u, 0)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*2)
	if !openClipFor(mainWnd) {
		return fmt.Errorf("OpenClipboard failed")
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	h := globalBytes(append([]byte(nil), b...))
	if h == 0 {
		return fmt.Errorf("GlobalAlloc failed")
	}
	if r, _, e := pSetClipboardData.Call(13, h); r == 0 { // CF_UNICODETEXT
		pGlobalFree.Call(h)
		return e
	}
	return nil
}
