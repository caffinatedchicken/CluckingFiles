package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync/atomic"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
	"github.com/caffinatedchicken/CluckingFiles/internal/ops"
)

// ---- M2: search (Alt+F7) ----

type searchState struct {
	root, query string
}

var lastQuery string

func searchItems(p *pane) {
	defer focusActive()
	if job.running {
		return
	}
	root := p.path
	if p.search != nil {
		root = p.search.root
	}
	if root == "" {
		setText(statusLbl, tr("ops.nodrive"))
		return
	}
	q := lastQuery
	var c ops.Criteria
	for {
		setText(statusLbl, tr("search.syntax"))
		var ok bool
		q, ok = askName(mainWnd, tr("search.title"), fmt.Sprintf(tr("search.prompt"), listing.Visible(root)), q, 0)
		if !ok {
			setText(statusLbl, "")
			return
		}
		var err error
		c, err = ops.ParseQuery(q)
		if err == nil {
			break
		}
		msgBox(mainWnd, tr("search.bad")+"\n\n"+err.Error(), tr("search.title"), mbOK|mbIconWarning)
	}
	lastQuery = q
	var found atomic.Int64
	startGeneric(func(ctx context.Context, prog *ops.Progress) func() {
		var res []ops.Result
		st, err := ops.Search(ctx, root, c, func(r ops.Result) {
			res = append(res, r)
			found.Add(1)
		}, prog)
		return func() { showResults(p, root, q, res, st, err) }
	}, func(prog *ops.Progress) string {
		cur, _ := prog.Current.Load().(string)
		return fmt.Sprintf(tr("search.progress"), found.Load(), prog.Files.Load(), listing.Visible(cur))
	})
}

func showResults(p *pane, root, q string, res []ops.Result, st ops.SearchStats, err error) {
	defer focusActive()
	if err != nil && !errors.Is(err, ops.ErrCancelled) {
		msgBox(mainWnd, errText("err.read", root, err), tr("search.title"), mbOK|mbIconWarning)
		return
	}
	if p.filter != "" {
		hideFilter(p)
	}
	es := []listing.Entry{{Name: "..", Kind: listing.Up, Size: -1}}
	for _, r := range res {
		e := listing.Entry{Name: r.Rel, Size: r.Size, Mod: r.Mod, Kind: listing.File}
		if r.Dir {
			e.Kind = listing.Dir
		}
		es = append(es, e)
	}
	p.search = &searchState{root: root, query: q}
	p.path, p.all, p.entries = root, es, es
	send(p.list, lvmSetItemCount, uintptr(len(es)), 0)
	fitColumns(p) // a scroll bar may have come or gone
	pInvalidateRect.Call(p.list, 0, 1)
	selectOnly(p.list, min(1, len(es)-1))
	updateLabels()
	msg := fmt.Sprintf(tr("search.done"), len(res), st.Files, st.Folders)
	if errors.Is(err, ops.ErrCancelled) {
		msg = fmt.Sprintf(tr("search.stopped"), len(res))
	}
	if st.Truncated {
		msg += " · " + fmt.Sprintf(tr("search.truncated"), ops.MaxResults)
	}
	if st.Unreadable > 0 {
		msg += " · " + fmt.Sprintf(tr("search.unreadable"), st.Unreadable)
	}
	setText(statusLbl, msg+" · "+tr("search.howto"))
}

// openResult: Enter on a result opens its folder with the item selected.
func openResult(p *pane) {
	i := focused(p.list)
	if i < 0 || i >= len(p.entries) {
		return
	}
	root := p.search.root
	e := p.entries[i]
	if e.Kind == listing.Up {
		navigate(p, root, "")
		return
	}
	full := filepath.Join(root, e.Name)
	navigate(p, filepath.Dir(full), filepath.Base(full))
}
