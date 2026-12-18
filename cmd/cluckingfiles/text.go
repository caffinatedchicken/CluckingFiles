package main

// Minimal two-language text table (Danish when Windows' UI language is
// Danish, English otherwise). A full i18n layer comes with milestone 2.

var lang = "en"

var texts = map[string][2]string{ // [en, da]
	"col.name":     {"Name", "Navn"},
	"col.size":     {"Size", "Størrelse"},
	"col.date":     {"Modified", "Ændret"},
	"col.attr":     {"Attr", "Attr"},
	"drives":       {"Drives", "Drev"},
	"dir":          {"<DIR>", "<MAPPE>"},
	"link":         {"<LINK>", "<LINK>"},
	"linkdir":      {"<LINK→DIR>", "<LINK→MAPPE>"},
	"drive":        {"<DRIVE>", "<DREV>"},
	"up":           {"<UP>", "<OP>"},
	"run.title":    {"Run program?", "Kør program?"},
	"run.q":        {"Run this program?\n\n%s\n\nWindows' own SmartScreen check still applies.", "Vil du køre dette program?\n\n%s\n\nWindows' egen SmartScreen-kontrol gælder stadig."},
	"err.open":     {"Cannot open %s.", "Kan ikke åbne %s."},
	"err.read":     {"Cannot show %s.", "Kan ikke vise %s."},
	"why.denied":   {"Access denied – Windows does not allow listing this folder.", "Adgang nægtet – Windows tillader ikke at vise denne mappe."},
	"why.notfound": {"It no longer exists.", "Den findes ikke længere."},
	"why.notready": {"The drive is not ready (no disc or card inserted?).", "Drevet er ikke klar (ingen disk eller kort sat i?)."},
	"why.other":    {"Windows reported an error.", "Windows meldte en fejl."},
	"detail":       {"Details: %v", "Detaljer: %v"},
	"linkto":       {"→ %s", "→ %s"},
	"status":       {"%d folders, %d files, %s", "%d mapper, %d filer, %s"},
	"status.sel":   {"%d selected", "%d valgt"},
	"hint":         {"Tab switch · Enter open · Backspace up · Ctrl+R refresh", "Tab skift · Enter åbn · Backspace op · Ctrl+R opdatér"},
	"title":        {"CluckingFiles %s – browse only", "CluckingFiles %s – kun bladring"},
	"err.notfound": {"%s no longer exists – showing %s", "%s findes ikke længere – viser %s"},
}

func tr(key string) string {
	t, ok := texts[key]
	if !ok {
		return key
	}
	if lang == "da" {
		return t[1]
	}
	return t[0]
}
