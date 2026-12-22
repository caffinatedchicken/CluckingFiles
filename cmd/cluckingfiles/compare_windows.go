package main

import (
	"fmt"
	"strings"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
)

// ---- Compare folders (Shift+F2) ----
//
// Compares the two panes by name, size and time (±2 s), selects in each pane
// what exists only there, is newer there, or differs – so F5 can copy it
// across. Read-only: nothing is changed. Folders are compared by presence,
// not opened; links are never followed.

func compareFolders() {
	l, r := panes[0], panes[1]
	defer focusActive()
	for _, p := range panes {
		if p == nil || p.path == "" || p.search != nil {
			setText(statusLbl, tr("cmp.needFolders"))
			return
		}
	}
	if strings.EqualFold(l.path, r.path) {
		setText(statusLbl, tr("cmp.same"))
		return
	}
	res := listing.Compare(l.entries, r.entries)
	selectAll(l, false)
	selectAll(r, false)
	for _, i := range res.SelectL {
		setSel(l.list, i, true)
	}
	for _, i := range res.SelectR {
		setSel(r.list, i, true)
	}
	c := res.Counts
	summary := fmt.Sprintf(tr("cmp.summary"),
		c[listing.Same], c[listing.OnlyLeft], c[listing.LeftNewer], c[listing.OnlyRight], c[listing.RightNewer],
		c[listing.Differs]+c[listing.KindDiffers], res.FolderPair)
	if l.filter != "" || r.filter != "" || cfg.HideHidden {
		summary += "\n\n" + tr("cmp.filtered")
	}
	if len(res.SelectL)+len(res.SelectR) == 0 {
		head := tr("cmp.equal")
		if res.FolderPair > 0 {
			head = fmt.Sprintf(tr("cmp.equalButFolders"), res.FolderPair)
		}
		summary = head + "\n\n" + summary
	}
	updateStatus()
	setText(statusLbl, fmt.Sprintf(tr("cmp.status"), len(res.SelectL), len(res.SelectR)))
	title, _, _ := strings.Cut(tr("m.compare"), "\t") // without the menu's key hint
	msgBox(mainWnd, summary, title, mbOK|mbIconInformation)
}
