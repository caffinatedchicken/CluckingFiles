package ops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
)

// Criteria for a search. Zero values mean "any".
type Criteria struct {
	Names         []string // every term must match (AND); inside a term ";" means OR
	MinSize       int64    // -1 = none
	MaxSize       int64    // -1 = none
	After, Before time.Time
	Text          string // file content contains (UTF-8/ASCII, case-insensitive)
}

// ParseQuery reads a one-line search:
//
//	*.mp4 >100MB <2GB efter:2026-01-01 før:2026-06-01 tekst:"some words"
//
// English keys work too (after:, before:, text:). Bare words are name terms
// that must all match (AND); inside one term ";" gives alternatives (OR),
// e.g. "*.epub;*.pdf wicca". A trailing comma is ignored. Sizes use B, KB,
// MB, GB, TB (1024).
func ParseQuery(q string) (Criteria, error) {
	c := Criteria{MinSize: -1, MaxSize: -1}
	for _, tok := range tokens(q) {
		low := strings.ToLower(tok)
		switch {
		case strings.HasPrefix(low, ">=") || strings.HasPrefix(low, ">"):
			n, err := parseSize(strings.TrimLeft(low, ">="))
			if err != nil {
				return c, err
			}
			c.MinSize = n
		case strings.HasPrefix(low, "<=") || strings.HasPrefix(low, "<"):
			n, err := parseSize(strings.TrimLeft(low, "<="))
			if err != nil {
				return c, err
			}
			c.MaxSize = n
		case hasKey(low, "efter:", "after:"):
			t, err := parseDate(tok[strings.IndexByte(tok, ':')+1:])
			if err != nil {
				return c, err
			}
			c.After = t
		case hasKey(low, "før:", "for:", "before:"):
			t, err := parseDate(tok[strings.IndexByte(tok, ':')+1:])
			if err != nil {
				return c, err
			}
			c.Before = t
		case hasKey(low, "tekst:", "text:"):
			c.Text = tok[strings.IndexByte(tok, ':')+1:]
			if c.Text == "" {
				return c, errors.New("tekst: needs some text")
			}
		default:
			if t := strings.TrimRight(tok, ","); t != "" {
				c.Names = append(c.Names, t)
			}
		}
	}
	return c, nil
}

func hasKey(s string, keys ...string) bool {
	for _, k := range keys {
		if strings.HasPrefix(s, k) {
			return true
		}
	}
	return false
}

// tokens splits on spaces but keeps "quoted parts" together (quotes removed).
func tokens(q string) []string {
	var out []string
	var cur strings.Builder
	in := false
	for _, r := range q {
		switch {
		case r == '"':
			in = !in
		case r == ' ' && !in:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func parseSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	mult := int64(1)
	for _, u := range []struct {
		suf string
		m   int64
	}{{"TB", 1 << 40}, {"GB", 1 << 30}, {"MB", 1 << 20}, {"KB", 1 << 10}, {"T", 1 << 40}, {"G", 1 << 30}, {"M", 1 << 20}, {"K", 1 << 10}, {"B", 1}} {
		if strings.HasSuffix(s, u.suf) {
			s, mult = strings.TrimSuffix(s, u.suf), u.m
			break
		}
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil || f < 0 {
		return 0, fmt.Errorf("size %q not understood", s)
	}
	return int64(f * float64(mult)), nil
}

func parseDate(s string) (time.Time, error) {
	for _, l := range []string{"2006-01-02", "02-01-2006", "02.01.2006"} {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("date %q not understood (use 2026-12-22)", s)
}

// Result is one found item.
type Result struct {
	Rel  string // relative to the search root
	Dir  bool
	Size int64
	Mod  time.Time
}

// SearchStats tells what the search could not look into.
type SearchStats struct {
	Folders, Files int // looked at
	Unreadable     int // folders or files that could not be read (skipped)
	Truncated      bool
}

const MaxResults = 5000

// Search walks root and calls found for each match. Links and junctions are
// never followed. Unreadable folders are skipped and counted.
func Search(ctx context.Context, root string, c Criteria, found func(Result), prog *Progress) (SearchStats, error) {
	var st SearchStats
	n := 0
	needle := []byte(strings.ToLower(c.Text))
	err := filepath.WalkDir(long(root), func(p string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ErrCancelled
		}
		if err != nil {
			st.Unreadable++
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if p == long(root) {
			return nil
		}
		if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil // a link: never followed, not a result
		}
		rel, _ := filepath.Rel(long(root), p)
		if d.IsDir() {
			st.Folders++
			if prog != nil {
				prog.Current.Store(rel)
			}
			if c.Text == "" && c.MinSize < 0 && c.MaxSize < 0 && len(c.Names) > 0 && nameOK(d.Name(), c) && dateOK(d, c) {
				n++
				found(Result{Rel: rel, Dir: true, Size: -1, Mod: modOf(d)})
			}
		} else {
			st.Files++
			if prog != nil {
				prog.Files.Add(1)
			}
			if !nameOK(d.Name(), c) {
				return nil
			}
			fi, err := d.Info()
			if err != nil {
				st.Unreadable++
				return nil
			}
			if c.MinSize >= 0 && fi.Size() < c.MinSize || c.MaxSize >= 0 && fi.Size() > c.MaxSize || !dateOK(d, c) {
				return nil
			}
			if len(needle) > 0 {
				ok, err := contains(ctx, p, needle)
				if errors.Is(err, ErrCancelled) {
					return err
				}
				if err != nil {
					st.Unreadable++
					return nil
				}
				if !ok {
					return nil
				}
			}
			n++
			found(Result{Rel: rel, Size: fi.Size(), Mod: fi.ModTime()})
		}
		if n >= MaxResults {
			st.Truncated = true
			return fs.SkipAll
		}
		return nil
	})
	if errors.Is(err, ErrCancelled) {
		return st, ErrCancelled
	}
	return st, err
}

func modOf(d fs.DirEntry) time.Time {
	if fi, err := d.Info(); err == nil {
		return fi.ModTime()
	}
	return time.Time{}
}

func dateOK(d fs.DirEntry, c Criteria) bool {
	if c.After.IsZero() && c.Before.IsZero() {
		return true
	}
	m := modOf(d)
	if m.IsZero() {
		return false
	}
	return (c.After.IsZero() || !m.Before(c.After)) && (c.Before.IsZero() || m.Before(c.Before))
}

// contains streams the file and looks for needle (already lower case),
// case-insensitive for ASCII and UTF-8. Chunks overlap so a match on a chunk
// border is not missed.
func contains(ctx context.Context, path string, needle []byte) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	buf := make([]byte, 1<<20)
	carry := []byte{}
	for {
		if ctx.Err() != nil {
			return false, ErrCancelled
		}
		k, rerr := f.Read(buf)
		if k > 0 {
			chunk := append(carry, buf[:k]...)
			if bytes.Contains(bytes.ToLower(chunk), needle) {
				return true, nil
			}
			keep := len(needle) + 4
			if keep > len(chunk) {
				keep = len(chunk)
			}
			carry = append([]byte{}, chunk[len(chunk)-keep:]...)
		}
		if rerr == io.EOF {
			return false, nil
		}
		if rerr != nil {
			return false, rerr
		}
	}
}

// nameOK: every name term matches.
func nameOK(name string, c Criteria) bool {
	for _, t := range c.Names {
		if !listing.Match(name, t) {
			return false
		}
	}
	return true
}
