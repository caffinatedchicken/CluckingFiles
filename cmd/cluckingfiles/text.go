package main

// Minimal two-language text table (Danish when Windows' UI language is
// Danish, English otherwise). A full i18n layer comes with milestone 2.

var lang = "en"

var texts = map[string][2]string{ // [en, da]
	"col.name":          {"Name", "Navn"},
	"col.size":          {"Size", "Størrelse"},
	"col.date":          {"Modified", "Ændret"},
	"col.attr":          {"Attr", "Attr"},
	"drives":            {"Drives", "Drev"},
	"dir":               {"<DIR>", "<MAPPE>"},
	"link":              {"<LINK>", "<LINK>"},
	"linkdir":           {"<LINK→DIR>", "<LINK→MAPPE>"},
	"drive":             {"<DRIVE>", "<DREV>"},
	"up":                {"<UP>", "<OP>"},
	"run.title":         {"Run program?", "Kør program?"},
	"run.q":             {"Run this program?\n\n%s\n\nWindows' own SmartScreen check still applies.", "Vil du køre dette program?\n\n%s\n\nWindows' egen SmartScreen-kontrol gælder stadig."},
	"err.open":          {"Cannot open %s.", "Kan ikke åbne %s."},
	"err.read":          {"Cannot show %s.", "Kan ikke vise %s."},
	"why.denied":        {"Access denied – Windows does not allow listing this folder.", "Adgang nægtet – Windows tillader ikke at vise denne mappe."},
	"why.notfound":      {"It no longer exists.", "Den findes ikke længere."},
	"why.notready":      {"The drive is not ready (no disc or card inserted?).", "Drevet er ikke klar (ingen disk eller kort sat i?)."},
	"why.other":         {"Windows reported an error.", "Windows meldte en fejl."},
	"detail":            {"Details: %v", "Detaljer: %v"},
	"linkto":            {"→ %s", "→ %s"},
	"status":            {"%d folders, %d files, %s", "%d mapper, %d filer, %s"},
	"status.sel":        {"%d selected", "%d valgt"},
	"hint":              {"Tab switch · F2 rename · F5 copy · F7 new folder · F8 delete", "Tab skift · F2 omdøb · F5 kopiér · F7 ny mappe · F8 slet"},
	"title":             {"CluckingFiles %s – alpha", "CluckingFiles %s – alpha"},
	"ok":                {"OK", "OK"},
	"cancel":            {"Cancel", "Annullér"},
	"notyet":            {"Move comes in the next build – nothing was changed.", "Flyt kommer i næste version – intet blev ændret."},
	"ops.nodrive":       {"Open a drive or folder first.", "Åbn et drev eller en mappe først."},
	"ops.newtitle":      {"New folder", "Ny mappe"},
	"ops.newname":       {"New folder", "Ny mappe"},
	"ops.newprompt":     {"Name of the new folder in %s:", "Navn på den nye mappe i %s:"},
	"ops.rentitle":      {"Rename", "Omdøb"},
	"ops.renprompt":     {"New name for %s:", "Nyt navn til %s:"},
	"ops.exists":        {"“%s” already exists here. Nothing was changed – choose another name.", "“%s” findes allerede her. Intet blev ændret – vælg et andet navn."},
	"ops.badname":       {"“%s” cannot be used as a name. Nothing was changed.", "“%s” kan ikke bruges som navn. Intet blev ændret."},
	"ops.failed":        {"Could not change %s. Nothing else was changed.", "Kunne ikke ændre %s. Intet andet blev ændret."},
	"name.1":            {"The name is empty.", "Navnet er tomt."},
	"name.2":            {"“.” and “..” are reserved.", "“.” og “..” er reserverede."},
	"name.3":            {`Windows does not allow < > : " / \ | ? * or control characters in names.`, `Windows tillader ikke < > : " / \ | ? * eller styretegn i navne.`},
	"name.4":            {"Windows reserves this name (CON, NUL, COM1 … – also with an extension).", "Windows reserverer dette navn (CON, NUL, COM1 … – også med endelse)."},
	"name.5":            {"A name cannot end with a space or a dot – Windows would silently remove it.", "Et navn kan ikke ende med mellemrum eller punktum – Windows ville fjerne det uden at sige det."},
	"name.6":            {"The name is too long (max 255 characters).", "Navnet er for langt (højst 255 tegn)."},
	"name.7":            {"The name contains invisible characters that can make it look like something else.", "Navnet indeholder usynlige tegn, der kan få det til at ligne noget andet."},
	"menu.open":         {"Open", "Åbn"},
	"menu.copy":         {"Copy to other pane\tF5", "Kopiér til anden rude\tF5"},
	"copy.title":        {"Copy", "Kopiér"},
	"copy.q":            {"Copy %s to %s?", "Kopiér %s til %s?"},
	"copy.links":        {"%d link(s) will be skipped – copying links comes later.", "%d link(s) springes over – kopiering af links kommer senere."},
	"copy.conflict":     {"%d item(s) with the same name already exist there – nothing will be overwritten:", "%d element(er) med samme navn findes allerede dér – intet bliver overskrevet:"},
	"btn.copy":          {"Copy", "Kopiér"},
	"btn.skip":          {"Skip existing", "Spring eksisterende over"},
	"btn.keepboth":      {"Keep both – copy as (2)", "Behold begge – kopiér som (2)"},
	"copy.itself":       {"A folder cannot be copied into itself. Nothing was copied.", "En mappe kan ikke kopieres ind i sig selv. Intet blev kopieret."},
	"copy.nodst":        {"Open a folder in the other pane first – that is where the copy goes.", "Åbn en mappe i den anden rude først – det er dér, kopien lander."},
	"copy.failed":       {"Cannot copy to %s.", "Kan ikke kopiere til %s."},
	"copy.progress":     {"Copying … %d %% · %d of %d files · %s · Esc cancels", "Kopierer … %d %% · %d af %d filer · %s · Esc annullerer"},
	"copy.cancelling":   {"Cancelling – removing the unfinished file …", "Annullerer – fjerner den ufærdige fil …"},
	"copy.busy":         {"A copy is running – wait, or press Esc to cancel.", "En kopiering kører – vent, eller tryk Esc for at annullere."},
	"copy.done":         {"Copied %d file(s).", "Kopierede %d fil(er)."},
	"copy.cancelled":    {"Cancelled. %d file(s) were copied completely; no half files were left.", "Annulleret. %d fil(er) blev kopieret helt; ingen halve filer blev efterladt."},
	"copy.skipped":      {"%d skipped (already there)", "%d sprunget over (fandtes)"},
	"copy.renamed":      {"%d kept as “(2)”", "%d gemt som “(2)”"},
	"copy.linksskipped": {"%d link(s) skipped", "%d link(s) sprunget over"},
	"copy.errors":       {"%d item(s) could not be copied:", "%d element(er) kunne ikke kopieres:"},
	"menu.cut":          {"Cut (coming)", "Klip (kommer)"},
	"menu.paste":        {"Paste (coming)", "Sæt ind (kommer)"},
	"menu.delete":       {"Delete to Recycle Bin\tF8", "Slet til Papirkurv\tF8"},
	"del.title":         {"Delete", "Slet"},
	"del.q":             {"Move %s to the Recycle Bin?", "Flyt %s til Papirkurven?"},
	"del.nitems":        {"%d items", "%d elementer"},
	"del.totals":        {"%d files, %d folders, %s", "%d filer, %d mapper, %s"},
	"del.atleast":       {"At least ", "Mindst "},
	"del.links":         {"%d link(s): only the link is removed – what it points to is not touched.", "%d link(s): kun linket fjernes – det, det peger på, røres ikke."},
	"del.done":          {"%s moved to the Recycle Bin.", "%s flyttet til Papirkurven."},
	"del.aborted":       {"Cancelled – Windows would have deleted permanently. Nothing more was changed.", "Annulleret – Windows ville have slettet permanent. Intet mere blev ændret."},
	"del.nobin":         {"This drive has no Recycle Bin, so deleting here would be permanent. Nothing was deleted. (Permanent delete comes in a later build.)", "Dette drev har ingen Papirkurv, så sletning her ville være permanent. Intet blev slettet. (Permanent sletning kommer i en senere version.)"},
	"del.toolong":       {"The Recycle Bin cannot take paths over 259 characters:\n%s\n\nNothing was deleted.", "Papirkurven kan ikke tage stier over 259 tegn:\n%s\n\nIntet blev slettet."},
	"del.failed":        {"Not everything could be moved to the Recycle Bin. Refresh to see what is left.", "Ikke alt kunne flyttes til Papirkurven. Opdatér for at se, hvad der er tilbage."},
	"del.permlater":     {"Permanent delete (Shift+F8) comes last, in a later build – nothing was changed.", "Permanent sletning (Shift+F8) kommer til sidst, i en senere version – intet blev ændret."},
	"menu.rename":       {"Rename\tF2", "Omdøb\tF2"},
	"menu.newfolder":    {"New folder\tF7", "Ny mappe\tF7"},
	"menu.props":        {"Properties (coming)", "Egenskaber (kommer)"},
	"err.notfound":      {"%s no longer exists – showing %s", "%s findes ikke længere – viser %s"},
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
