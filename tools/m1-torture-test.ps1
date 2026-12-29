<#
  CluckingFiles – M1 torture test ("never lose a file")
  ----------------------------------------------------
  Builds a throw-away folder tree full of nasty cases, tells you what to do in
  CluckingFiles for each test, and then checks the result itself with SHA-256.

  Safe by design:
  - Only touches the test folder (default: Desktop\CF-test) and, for the
    cross-drive test, a folder named CF-test-dest on the drive you choose.
  - Asks before every step. Nothing needs administrator rights.
  - Each attempt is written to the result file – a repeated test never
    hides a failed first try.
  - Junctions are removed as links (rmdir) before anything is deleted, so
    cleanup can never follow a junction out of the test folder.

  Run:  powershell -ExecutionPolicy Bypass -File .\m1-torture-test.ps1
  Optional: -Root D:\somewhere\CF-test   -Other E:\   -Payload 300   -NoMany
  No second drive? T7 can make a temporary virtual disk (run PowerShell as administrator).
#>
param(
  [string]$Root    = (Join-Path ([Environment]::GetFolderPath('Desktop')) 'CF-test'),
  [string]$Other   = '',
  [int]   $Payload = 300,      # files of 2 MB for the kill test (300 = 600 MB)
  [switch]$NoMany              # skip the 100 000-file folder
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 2
$script:Results = New-Object System.Collections.ArrayList
$Stamp   = Get-Date -Format 'yyyyMMdd-HHmmss'
$Report  = Join-Path ([Environment]::GetFolderPath('Desktop')) "CF-test-result-$Stamp.txt"
$Marker  = '.cf-torture-test'

# ---------- helpers ----------------------------------------------------------
function Long([string]$p) { if ($p.StartsWith('\\?\')) { $p } else { '\\?\' + $p } }

function Say([string]$text, [string]$color = 'Gray') { Write-Host $text -ForegroundColor $color }

function Ask([string]$q) {
  while ($true) {
    $a = Read-Host "$q [j/n]"
    if ($a -match '^(j|y|ja|yes)$') { return $true }
    if ($a -match '^(n|nej|no)$')   { return $false }
  }
}

function Wait([string]$what) { [void](Read-Host "`n  -> $what`n     Tryk Enter, når du er færdig") }

function Result([string]$id, [string]$name, [string]$status, [string]$detail) {
  $null = $script:Results.Add([pscustomobject]@{
    Time = (Get-Date -Format 'HH:mm:ss'); Id = $id; Name = $name; Status = $status; Detail = $detail })
  $c = switch ($status) { 'PASS' {'Green'} 'FAIL' {'Red'} 'SKIPPED' {'DarkGray'} default {'Yellow'} }
  Say ("  [{0}] {1} {2} – {3}" -f $status, $id, $name, $detail) $c
  Save-Report
}

function Save-Report {
  $lines = @("CluckingFiles M1 torture test – $Stamp", "Test folder: $Root", "Other drive: $Other", '')
  foreach ($r in $script:Results) { $lines += ("{0}  {1,-4} {2,-8} {3} – {4}" -f $r.Time, $r.Id, $r.Status, $r.Name, $r.Detail) }
  $fail = @($script:Results | Where-Object Status -eq 'FAIL').Count
  $lines += '', "FAIL: $fail   (every attempt is listed – repeats do not replace earlier results)"
  [IO.File]::WriteAllLines($Report, $lines, (New-Object Text.UTF8Encoding $true))
}

function Hash([string]$path) {
  $fs = [IO.File]::Open((Long $path), 'Open', 'Read', 'ReadWrite')
  try { $sha = [Security.Cryptography.SHA256]::Create(); ([BitConverter]::ToString($sha.ComputeHash($fs))).Replace('-', '') }
  finally { $fs.Dispose() }
}

function Files([string]$dir) {
  # all files below $dir, long-path safe, never following junctions
  $out = New-Object System.Collections.ArrayList
  $stack = New-Object System.Collections.Stack
  $stack.Push((New-Object IO.DirectoryInfo (Long $dir)))
  while ($stack.Count) {
    $d = $stack.Pop()
    foreach ($e in $d.EnumerateFileSystemInfos()) {
      if ($e.Attributes -band [IO.FileAttributes]::ReparsePoint) { continue }
      if ($e -is [IO.DirectoryInfo]) { $stack.Push($e) } else { $null = $out.Add($e.FullName.Substring(4)) }
    }
  }
  return $out
}

function Manifest([string]$dir) {
  $m = @{}
  foreach ($f in (Files $dir)) { $m[$f.Substring($dir.Length).TrimStart('\')] = Hash $f }
  return $m
}

function WriteText([string]$path, [string]$text) { [IO.File]::WriteAllText((Long $path), $text) }
function MkDir([string]$path) { [void][IO.Directory]::CreateDirectory((Long $path)) }
function Exists([string]$path) { [IO.File]::Exists((Long $path)) -or [IO.Directory]::Exists((Long $path)) }
function RandomFile([string]$path, [int]$bytes) {
  $buf = New-Object byte[] $bytes; (New-Object Random).NextBytes($buf); [IO.File]::WriteAllBytes((Long $path), $buf)
}

function Junction([string]$link, [string]$target) {
  $o = cmd /c "mklink /J `"$link`" `"$target`"" 2>&1
  if ($LASTEXITCODE -ne 0) { throw "mklink failed: $o" }
}

function Remove-Junctions([string]$dir) {
  # remove every junction below $dir as a link only (rmdir never follows it)
  $stack = New-Object System.Collections.Stack
  $stack.Push((New-Object IO.DirectoryInfo (Long $dir)))
  while ($stack.Count) {
    $d = $stack.Pop()
    foreach ($e in $d.EnumerateDirectories()) {
      if ($e.Attributes -band [IO.FileAttributes]::ReparsePoint) { cmd /c "rmdir `"$($e.FullName.Substring(4))`"" | Out-Null }
      else { $stack.Push($e) }
    }
  }
}

function Safe-Delete([string]$dir) {
  if (-not (Exists $dir)) { return }
  if ((Split-Path $dir -Leaf) -notlike 'CF-test*') { throw "Refusing to delete $dir (name does not start with CF-test)" }
  # a virtual disk left attached by an interrupted run would keep its file locked
  $leftVhd = Join-Path $dir 'CF-test-disk.vhdx'
  if (Exists $leftVhd) { try { Dismount-DiskImage -ImagePath $leftVhd -ErrorAction Stop | Out-Null } catch { } }
  Remove-Junctions $dir
  [IO.Directory]::Delete((Long $dir), $true)
}

function Running { @(Get-Process -Name CluckingFiles -ErrorAction SilentlyContinue).Count -gt 0 }

function IsAdmin {
  ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole(
    [Security.Principal.WindowsBuiltInRole]::Administrator)
}

# A temporary virtual disk (VHDX) as the "other drive" for T7. Windows' own tools only:
# diskpart creates the file, the Storage cmdlets attach, initialise and format it.
$script:Vhd = $null
function New-TestVhd([int]$mb) {
  $vhd = Join-Path $Root 'CF-test-disk.vhdx'
  if (Test-Path -LiteralPath $vhd) {          # left over from an earlier attempt
    try { Dismount-DiskImage -ImagePath $vhd -ErrorAction Stop | Out-Null } catch { }
    Remove-Item -LiteralPath $vhd -Force
  }
  $label = 'CFTEST' + (Get-Random -Minimum 1000 -Maximum 9999)
  $dp = Join-Path $env:TEMP "cf-test-diskpart-$Stamp.txt"
  [IO.File]::WriteAllText($dp, "create vdisk file=`"$vhd`" maximum=$mb type=expandable`r`n")
  $o = diskpart /s $dp 2>&1; Remove-Item -LiteralPath $dp -Force
  if (-not (Test-Path -LiteralPath $vhd)) { throw "diskpart kunne ikke lave VHD-filen: $o" }
  $script:Vhd = $vhd
  try {
    Mount-DiskImage -ImagePath $vhd | Out-Null
    # The storage service needs a moment before a newly attached disk can be managed.
    $disk = $null
    for ($i = 0; $i -lt 20 -and -not $disk; $i++) {
      Start-Sleep -Milliseconds 500
      try { Update-HostStorageCache -ErrorAction Stop } catch { }
      $d = Get-DiskImage -ImagePath $vhd | Get-Disk -ErrorAction SilentlyContinue
      if ($d -and (Get-Disk -Number $d.Number -ErrorAction SilentlyContinue)) { $disk = $d }
    }
    if (-not $disk) { throw "Windows lod ikke PowerShell styre det virtuelle drev inden for 10 sekunder (i Windows Sandbox kan det være en begrænsning)" }
    if ($disk.PartitionStyle -eq 'RAW') { $disk = $disk | Initialize-Disk -PartitionStyle MBR -PassThru }
    # format first, letter afterwards – otherwise Explorer may pop up "you need to format the disk"
    $part = $disk | New-Partition -UseMaximumSize
    $part | Format-Volume -FileSystem NTFS -NewFileSystemLabel $label -Confirm:$false | Out-Null
    $part | Add-PartitionAccessPath -AssignDriveLetter
    $letter = ($disk | Get-Partition | Where-Object DriveLetter | Select-Object -First 1).DriveLetter
    if (-not $letter) { throw "det virtuelle drev fik intet drevbogstav" }
    return "$($letter):\"
  } catch {
    Remove-TestVhd    # never leave a half-made disk attached
    throw
  }
}
function Remove-TestVhd {
  if (-not $script:Vhd) { return }
  try { Dismount-DiskImage -ImagePath $script:Vhd | Out-Null } catch { Say "  Kunne ikke afmontere $($script:Vhd): $($_.Exception.Message)" 'Yellow' }
  if (Test-Path -LiteralPath $script:Vhd) { Remove-Item -LiteralPath $script:Vhd -Force }
  Say "  Det virtuelle drev er fjernet." 'Green'
  $script:Vhd = $null
}

# ---------- start --------------------------------------------------------------
Say "`nCluckingFiles – M1 torture test" 'Cyan'
Say "Testmappe: $Root"
Say "Resultatfil: $Report`n"

if ((Split-Path $Root -Leaf) -notlike 'CF-test*') { Say "Testmappens navn skal starte med CF-test." 'Red'; exit 1 }
if ((Exists $Root) -and -not (Exists (Join-Path $Root $Marker))) {
  Say "$Root findes allerede og er ikke lavet af dette script. Vælg en anden mappe med -Root." 'Red'; exit 1
}
if (-not (Running)) { Say "Tip: start CluckingFiles nu – du skal bruge den i hver test." 'Yellow' }

# ---------- 1. build the tree -------------------------------------------------
$S = Join-Path $Root 'source'      # left pane
$T = Join-Path $Root 'target'      # right pane

if (Exists (Join-Path $Root $Marker)) {
  Say "Testmappen findes fra en tidligere kørsel."
  if (Ask "Slet den og byg den forfra?") { Safe-Delete $Root }
}
if (-not (Exists $Root)) {
  Say "`nBygger testmapperne …" 'Cyan'
  MkDir $Root; WriteText (Join-Path $Root $Marker) 'made by m1-torture-test.ps1'
  MkDir $S; MkDir $T

  # long path (> 260 characters)
  $p = Join-Path $S 'long'
  for ($i = 1; $i -le 9; $i++) { $p = Join-Path $p ("level-$i-" + ('x' * 24)) }
  MkDir $p; WriteText (Join-Path $p 'deep.txt') 'the deepest egg'

  # unicode, spoofed and reserved names
  $u = Join-Path $S 'names'; MkDir $u
  WriteText (Join-Path $u 'æøå ÆØÅ.txt') 'danish'
  WriteText (Join-Path $u ('emoji ' + [char]::ConvertFromUtf32(0x1F414) + '.txt')) 'chicken'
  WriteText (Join-Path $u ('invoice' + [char]0x202E + 'txt.exe')) 'right-to-left override – looks like invoiceexe.txt'
  WriteText (Join-Path $u 'NUL.txt') 'reserved device name'
  WriteText (Join-Path $u 'trailing dot.') 'name ends with a dot'

  # junction to real files + junction loop
  $jt = Join-Path $S 'junction-target'; MkDir $jt
  1..3 | ForEach-Object { WriteText (Join-Path $jt "keep-me-$_.txt") "must survive #$_" }
  $jf = Join-Path $S 'junction-folder'; MkDir $jf
  WriteText (Join-Path $jf 'ordinary.txt') 'may be deleted'
  Junction (Join-Path $jf 'link-to-target') $jt
  $lp = Join-Path $S 'loop'; MkDir $lp
  WriteText (Join-Path $lp 'in-loop.txt') 'loop'
  Junction (Join-Path $lp 'back-to-loop') $lp

  # locked file
  $lk = Join-Path $S 'locked'; MkDir $lk
  WriteText (Join-Path $lk 'locked.bin') 'this one will be locked'
  WriteText (Join-Path $lk 'free-1.txt') 'free'; WriteText (Join-Path $lk 'free-2.txt') 'free'

  # big file for cancel (1 GB of zeros, created instantly)
  $fs = [IO.File]::Create((Long (Join-Path $S 'big.bin'))); $fs.SetLength(1GB); $fs.Dispose()

  # payload for the kill test
  $mp = Join-Path $S 'move-payload'; MkDir $mp
  Say "  Laver $Payload filer à 2 MB til flyttetesten …"
  for ($i = 1; $i -le $Payload; $i++) { RandomFile (Join-Path $mp ("egg-{0:D4}.bin" -f $i)) 2MB }

  # recycle bin
  WriteText (Join-Path $S 'recycle-me.txt') 'goes to the Recycle Bin'

  # 100 000 files
  if (-not $NoMany) {
    Say "  Laver 100 000 små filer (det tager et par minutter) …"
    $mn = Join-Path $S 'many'; MkDir $mn
    $bytes = [Text.Encoding]::ASCII.GetBytes('egg')
    for ($i = 1; $i -le 100000; $i++) {
      [IO.File]::WriteAllBytes((Long (Join-Path $mn ("f{0:D6}.txt" -f $i))), $bytes)
      if ($i % 20000 -eq 0) { Say "    $i" }
    }
  }
  Say "Færdig." 'Green'
}

Say "`nOpsætning i CluckingFiles: venstre rude = $S" 'Cyan'
Say   "                            højre rude  = $T"
Wait "Åbn de to mapper i CluckingFiles (Ctrl+L og indsæt stien)"

# ---------- tests ----------------------------------------------------------------
function Test-Long {
  $src = Join-Path $S 'long'; $before = Manifest $src
  Wait "T1 Lang sti: kopiér mappen 'long' fra venstre til højre (F5)"
  $dst = Join-Path $T 'long'
  if (-not (Exists $dst)) { Result 'T1' 'lang sti, kopi' 'FAIL' 'mappen kom ikke frem'; return }
  $after = Manifest $dst
  $ok = ($after.Count -eq $before.Count) -and (@($before.Keys | Where-Object { $after[$_] -ne $before[$_] }).Count -eq 0)
  if ($ok) { Result 'T1' 'lang sti, kopi' 'PASS' "deep.txt kom frem med samme SHA-256 (sti > 260 tegn)" }
  else     { Result 'T1' 'lang sti, kopi' 'FAIL' "før $($before.Count) filer, efter $($after.Count) eller hash afviger" }
  Wait "T1b Slet kopien 'long' i højre rude (F8 til papirkurven eller Shift+F8)"
  if (Exists $dst) { Result 'T1b' 'lang sti, slet' 'MANUAL' 'kopien findes stadig – hvad sagde CluckingFiles? (skriv det i noterne)' }
  else             { Result 'T1b' 'lang sti, slet' 'PASS' 'kopien er væk' }
  $still = Manifest $src
  if ($still.Count -eq $before.Count) { Result 'T1c' 'lang sti, kilde' 'PASS' 'originalen er urørt' }
  else { Result 'T1c' 'lang sti, kilde' 'FAIL' 'originalen har ændret sig' }
}

function Test-Names {
  $src = Join-Path $S 'names'; $before = Manifest $src
  Wait "T2 Navne: kopiér mappen 'names' til højre (F5)"
  $dst = Join-Path $T 'names'
  if (-not (Exists $dst)) { Result 'T2' 'svære navne' 'FAIL' 'mappen kom ikke frem'; return }
  $after = Manifest $dst
  $missing = @($before.Keys | Where-Object { -not $after.ContainsKey($_) -or $after[$_] -ne $before[$_] })
  if ($missing.Count -eq 0) { Result 'T2' 'svære navne' 'PASS' 'æøå, emoji, RLO, NUL.txt og "trailing dot." kom frem med samme indhold' }
  else { Result 'T2' 'svære navne' 'FAIL' ("mangler/afviger: " + ($missing -join ', ')) }
  # The conflict dialog lists only the top-level items in conflict ("names"), so the spoofed file is checked in the list.
  Wait "T2b Gå ind i mappen 'names' i højre rude, og find filen, der starter med 'invoice'"
  $r = Ask "Står den som 'invoice⟦202e⟧txt.exe' (markeret), og IKKE som 'invoiceexe.txt'?"
  Result 'T2b' 'RLO i fillisten' ($(if ($r) {'PASS'} else {'FAIL'})) $(if ($r) {'det skjulte retningstegn blev vist'} else {'navnet blev vist forfalsket'})
}

function Test-Junction {
  $jt = Join-Path $S 'junction-target'; $before = Manifest $jt
  Say "`n  T3 er den vigtigste test: at slette en mappe med en junction må ALDRIG slette det, junctionen peger på." 'Cyan'
  Wait "T3 Slet mappen 'junction-folder' i venstre rude PERMANENT (Shift+F8)"
  $after = Manifest $jt
  $lost = @($before.Keys | Where-Object { -not $after.ContainsKey($_) -or $after[$_] -ne $before[$_] })
  if ($lost.Count -eq 0) { Result 'T3' 'junction-sletning' 'PASS' "alle $($before.Count) filer i junction-target overlevede" }
  else { Result 'T3' 'junction-sletning' 'FAIL' ("TABT: " + ($lost -join ', ')) }
  if (Exists (Join-Path $S 'junction-folder')) { Result 'T3b' 'junction-mappen selv' 'MANUAL' 'junction-folder findes stadig – blev den sprunget over med en besked?' }
  else { Result 'T3b' 'junction-mappen selv' 'PASS' 'junction-folder er væk, målet er urørt' }
}

function Test-Loop {
  $start = Get-Date
  Wait "T4 Junction-løkke: kopiér mappen 'loop' til højre (F5). Den peger på sig selv"
  $secs = [int]((Get-Date) - $start).TotalSeconds
  $dst = Join-Path $T 'loop'
  if (Exists $dst) {
    $link = Join-Path $dst 'back-to-loop'
    if (-not (Exists $link)) { Result 'T4' 'junction-løkke' 'PASS' "løkken blev sprunget over ($secs s)" }
    elseif ((New-Object IO.DirectoryInfo (Long $link)).Attributes -band [IO.FileAttributes]::ReparsePoint) {
      Result 'T4' 'junction-løkke' 'PASS' "løkken blev kopieret som link, ikke fulgt ($secs s)"
    } else {
      # a real folder: count how deep the copy went by following real folders only
      $depth = 1; $p = $link
      while ($depth -le 5) {
        $n = Join-Path $p 'back-to-loop'
        if (-not (Exists $n)) { break }
        if ((New-Object IO.DirectoryInfo (Long $n)).Attributes -band [IO.FileAttributes]::ReparsePoint) { break }
        $depth++; $p = $n
      }
      Result 'T4' 'junction-løkke' 'FAIL' "kopien fulgte løkken (mindst $depth niveau(er) som rigtige mapper)"
    }
  } else {
    $r = Ask "Kom der ingen kopi, men en tydelig besked om løkken?"
    Result 'T4' 'junction-løkke' ($(if ($r) {'PASS'} else {'FAIL'})) $(if ($r) {'afvist med besked'} else {'ingen kopi og ingen besked'})
  }
}

function Test-Locked {
  $lk = Join-Path $S 'locked'; $file = Join-Path $lk 'locked.bin'; $h = Hash $file
  $lock = [IO.File]::Open((Long $file), 'Open', 'Read', 'None')
  try {
    Say "`n  locked.bin er nu låst af dette script (ingen deling)." 'Cyan'
    Wait "T5 Flyt mappen 'locked' til højre (F6). Når CluckingFiles spørger om den låste fil: vælg 'Spring over'"
    $r = Ask "Stoppede CluckingFiles og spurgte om den låste fil?"
    Result 'T5' 'låst fil – spørger' ($(if ($r) {'PASS'} else {'FAIL'})) $(if ($r) {'pause + spørgsmål'} else {'intet spørgsmål'})
  } finally { $lock.Dispose() }
  if ((Exists $file) -and ((Hash $file) -eq $h)) { Result 'T5b' 'låst fil – intakt' 'PASS' 'locked.bin ligger stadig ved kilden, uændret' }
  elseif (Exists (Join-Path $T 'locked\locked.bin')) { Result 'T5b' 'låst fil – intakt' 'MANUAL' 'locked.bin ligger ved målet – valgte du Spring over?' }
  else { Result 'T5b' 'låst fil – intakt' 'FAIL' 'locked.bin findes ingen af stederne' }
  # Same drive: a folder move is one rename – all or nothing. Only a split (1 of 2) would be wrong.
  $free = @('free-1.txt','free-2.txt' | Where-Object { Exists (Join-Path $T "locked\$_") }).Count
  $atSource = @('free-1.txt','free-2.txt' | Where-Object { Exists (Join-Path $lk $_) }).Count
  if ($free + $atSource -ne 2) { Result 'T5c' 'låst fil – resten' 'FAIL' "frie filer: $free ved målet, $atSource ved kilden – én mangler" }
  elseif ($free -eq 1)     { Result 'T5c' 'låst fil – resten' 'FAIL' 'mappen blev delt: 1 fri fil flyttet, 1 blev' }
  else { Result 'T5c' 'låst fil – resten' 'PASS' $(if ($free -eq 2) {'de 2 frie filer blev flyttet'} else {'alt eller intet: mappen blev samlet ved kilden (én omdøbning)'}) }
}

function Test-Cancel {
  $big = Join-Path $S 'big.bin'
  Wait "T6 Kopiér 'big.bin' (1 GB) til højre (F5), og tryk Esc, mens den kopierer"
  $parts = @(Get-ChildItem -LiteralPath $T -Force -Filter '*.cluckpart' -ErrorAction SilentlyContinue).Count
  $arrived = Exists (Join-Path $T 'big.bin')
  if (-not $arrived -and $parts -eq 0) { Result 'T6' 'annullér midtvejs' 'PASS' 'ingen halv fil og ingen .cluckpart ved målet' }
  elseif ($arrived) { Result 'T6' 'annullér midtvejs' 'MANUAL' 'big.bin kom helt frem – nåede du at trykke Esc?' }
  else { Result 'T6' 'annullér midtvejs' 'FAIL' "$parts .cluckpart-fil(er) blev liggende" }
  if ((Get-Item -LiteralPath $big).Length -eq 1GB) { Result 'T6b' 'annullér – kilde' 'PASS' 'big.bin er urørt' }
  else { Result 'T6b' 'annullér – kilde' 'FAIL' 'big.bin har ændret størrelse' }
  if ($arrived) { [IO.File]::Delete((Long (Join-Path $T 'big.bin'))) }
}

function Test-Kill {
  if (-not $Other) {
    Say "`n  T7 kræver et andet drev (USB-stik, anden disk – eller et midlertidigt virtuelt drev)." 'Cyan'
    $script:Other = Read-Host "  Skriv et drev, der findes (tom = intet andet drev – så kan jeg lave et virtuelt)"
  }
  if ($script:Other -and -not (Test-Path -LiteralPath ([IO.Path]::GetPathRoot($script:Other)))) {
    Say "  Drevet $($script:Other) findes ikke på denne pc." 'Yellow'
    $script:Other = ''
  }
  if (-not $script:Other) {
    $mb = [math]::Max(1024, $Payload * 2 + 512)
    if (-not (Ask "  Skal jeg lave et midlertidigt virtuelt drev på $mb MB til testen (fjernes bagefter)?")) {
      Result 'T7' 'dræbt midt i flytning' 'SKIPPED' 'intet andet drev'; return
    }
    if (-not (IsAdmin)) {
      Say "  Et virtuelt drev kræver administrator: start PowerShell med 'Kør som administrator' og kør scriptet igen." 'Yellow'
      Result 'T7' 'dræbt midt i flytning' 'SKIPPED' 'virtuelt drev kræver administrator'; return
    }
    Say "  Laver det virtuelle drev …"
    try { $script:Other = New-TestVhd $mb }
    catch {
      # could not be run here – that is not a CluckingFiles result
      Result 'T7' 'dræbt midt i flytning' 'SKIPPED' ("virtuelt drev ikke muligt her: " + $_.Exception.Message); $script:Other = ''; return
    }
    Say "  Det virtuelle drev er $($script:Other)" 'Green'
  }
  if ([IO.Path]::GetPathRoot($script:Other) -eq [IO.Path]::GetPathRoot($Root)) {
    Result 'T7' 'dræbt midt i flytning' 'SKIPPED' 'samme drev som testmappen – en flytning er så bare en omdøbning'; return
  }
  $dest = Join-Path $script:Other 'CF-test-dest'; Safe-Delete $dest; MkDir $dest
  $src = Join-Path $S 'move-payload'
  Say "  Regner fingeraftryk ud for $Payload filer …"
  $before = Manifest $src
  Say "`n  Højre rude: $dest" 'Cyan'
  Say   "  Når du starter flytningen, holder scriptet øje og LUKKER CluckingFiles hårdt, når cirka en tredjedel er fremme." 'Yellow'
  Wait "Åbn $dest i højre rude, markér 'move-payload' til venstre, tryk F6 og bekræft – tryk så Enter her MED DET SAMME"
  $want = [math]::Max(3, [int]($Payload / 3)); $deadline = (Get-Date).AddMinutes(10); $killed = $false
  while ((Get-Date) -lt $deadline) {
    $n = 0; $d = Join-Path $dest 'move-payload'
    if (Exists $d) { $n = @([IO.Directory]::GetFiles((Long $d))).Count }
    if ($n -ge $want) { Get-Process -Name CluckingFiles -ErrorAction SilentlyContinue | Stop-Process -Force; $killed = $true; break }
    if (-not (Running)) { break }
    Start-Sleep -Milliseconds 100
  }
  if (-not $killed) { Result 'T7' 'dræbt midt i flytning' 'MANUAL' 'nåede ikke at dræbe processen undervejs (for hurtig eller lukket)'; }
  Start-Sleep -Seconds 1
  $lost = 0; $both = 0; $atSrc = 0; $atDst = 0
  foreach ($k in $before.Keys) {
    $a = Join-Path $src $k; $b = Join-Path (Join-Path $dest 'move-payload') $k
    $okA = (Exists $a) -and ((Hash $a) -eq $before[$k]); $okB = (Exists $b) -and ((Hash $b) -eq $before[$k])
    if ($okA -and $okB) { $both++ } elseif ($okA) { $atSrc++ } elseif ($okB) { $atDst++ } else { $lost++ }
  }
  $parts = @(Get-ChildItem -LiteralPath $dest -Recurse -Force -Filter '*.cluckpart' -ErrorAction SilentlyContinue).Count
  $detail = "kilde $atSrc · mål $atDst · begge $both · TABT $lost · .cluckpart $parts"
  if ($lost -eq 0) { Result 'T7' 'dræbt midt i flytning' 'PASS' $detail } else { Result 'T7' 'dræbt midt i flytning' 'FAIL' $detail }
  Wait "T7b Start CluckingFiles igen, og se, hvad den siger om den afbrudte flytning"
  $r = Read-Host "  Hvad viste den? (fx 'genoptag-dialog', 'intet') "
  Result 'T7b' 'efter nedbrud' 'MANUAL' "ejeren så: $r"
  if ($script:Vhd) {
    Say "  Luk CluckingFiles' visning af $($script:Other), før drevet fjernes (fx gå til C:\ i højre rude)." 'Cyan'
    if (Ask "  Fjern det virtuelle drev nu?") { Remove-TestVhd; $script:Other = '' }
  }
}

function Test-Many {
  if ($NoMany) { Result 'T8' '100 000 filer' 'SKIPPED' '-NoMany'; return }
  $start = Get-Date
  Wait "T8 Åbn mappen 'many' (100 000 filer) i venstre rude, og scroll fra top til bund"
  $secs = [int]((Get-Date) - $start).TotalSeconds
  $r = Ask "Var den hurtig og glat (ingen frysning over et par sekunder)?"
  Result 'T8' '100 000 filer' ($(if ($r) {'PASS'} else {'FAIL'})) "ejerens vurdering, ca. $secs s inkl. scroll"
}

function Test-Recycle {
  $f = Join-Path $S 'recycle-me.txt'
  Wait "T9 Slet 'recycle-me.txt' med F8 (papirkurven)"
  if (Exists $f) { Result 'T9' 'papirkurv' 'FAIL' 'filen ligger der stadig'; return }
  $bin = (New-Object -ComObject Shell.Application).NameSpace(10)
  $found = @($bin.Items() | Where-Object { $_.Name -like 'recycle-me*' }).Count
  if ($found) { Result 'T9' 'papirkurv' 'PASS' 'filen er i papirkurven og kan gendannes' }
  else { Result 'T9' 'papirkurv' 'FAIL' 'filen er væk, men ikke i papirkurven' }
}

$tests = @(
  @{ Id='T1'; Name='Lang sti (> 260 tegn)';          Run={ Test-Long } },
  @{ Id='T2'; Name='Svære navne (æøå, emoji, RLO)';  Run={ Test-Names } },
  @{ Id='T3'; Name='Junction-sletning (vigtigst)';   Run={ Test-Junction } },
  @{ Id='T4'; Name='Junction-løkke';                 Run={ Test-Loop } },
  @{ Id='T5'; Name='Låst fil';                       Run={ Test-Locked } },
  @{ Id='T6'; Name='Annullér midt i kopi';           Run={ Test-Cancel } },
  @{ Id='T7'; Name='Dræbt midt i flytning (2 drev)'; Run={ Test-Kill } },
  @{ Id='T8'; Name='Mappe med 100 000 filer';        Run={ Test-Many } },
  @{ Id='T9'; Name='Papirkurv';                      Run={ Test-Recycle } }
)

# NB: PowerShell variable names ignore case – the loop variable must not be $t ($T is the target folder).
foreach ($test in $tests) {
  Say "`n=== $($test.Id) – $($test.Name) ===" 'Cyan'
  if (-not (Ask "Kør $($test.Id)?")) { Result $test.Id $test.Name 'SKIPPED' 'fravalgt'; continue }
  do {
    try { & $test.Run } catch { Result $test.Id $test.Name 'FAIL' ("scriptfejl: " + $_.Exception.Message) }
  } while (Ask "Kør $($test.Id) igen? (det første forsøg står stadig i rapporten)")
}

# ---------- end ------------------------------------------------------------------
$fail = @($script:Results | Where-Object Status -eq 'FAIL').Count
Say "`nFærdig. FAIL: $fail. Resultat: $Report" $(if ($fail) {'Red'} else {'Green'})
if (Ask "Ryd op (slet $Root$(if ($Other) {" og $(Join-Path $Other 'CF-test-dest')"}))?") {
  if ($Other -and (Exists (Join-Path $Other 'CF-test-dest'))) { Safe-Delete (Join-Path $Other 'CF-test-dest') }
  Remove-TestVhd
  Safe-Delete $Root
  Say "Ryddet op. Resultatfilen bliver liggende." 'Green'
}
if ($script:Vhd) { Say "Bemærk: det virtuelle drev $($script:Other) er stadig monteret ($($script:Vhd)). Kør scriptet igen og ryd op, eller højreklik på drevet i Stifinder → Skub ud." 'Yellow' }
