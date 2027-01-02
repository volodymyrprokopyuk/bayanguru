package bayanguru

import (
	"cmp"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

// Space-separated string attributes (ton, frm, bss)
type Attrs []string

func (a *Attrs) UnmarshalText(b []byte) error {
  *a = strings.Fields(string(b))
  return nil
}

func (a Attrs) MarshalText() ([]byte, error) {
  return []byte(strings.Join(a, " ")), nil
}

type Piece struct {
  ID string `yaml:"id"`
  Tit string `yaml:"tit"`
  Sub string `yaml:"sub"`

  Com string `yaml:"com"`
  Arr string `yaml:"arr"`
  Art string `yaml:"art"`
  UkrArt string
  Aut string `yaml:"aut"`

  Src string `yaml:"src"`
  Lcs string `yaml:"lcs"`

  Org string `yaml:"org"`
  Sty string `yaml:"sty"`
  Gnr string `yaml:"gnr"`

  Ton Attrs `yaml:"ton"`
  Frm Attrs `yaml:"frm"`
  Bss Attrs `yaml:"bss"`

  Lvl string `yaml:"lvl"`
  Ens string `yaml:"ens"`
  // none prevents automatic Lyrics for this piece
  // Lyrics2 overrides automatic Lyrics with Lyrics2
  Lyr string `yaml:"lyr"`

  Desc string // Site catalog and piece view

  File string
  LyricsFile string
  ScoreURL string
  CanonURL string
  Similar []*Piece
  Meta bool
  // Ensemble: solo (ens: sol)
  RightHand, LeftHand string
  // Ensemble: duo (ens: duo)
  RightHandOne, LeftHandOne string
  RightHandTwo, LeftHandTwo string
  // Ensemble: vocal one (ens: vc1)
  Vocal string
  Lyrics string
  // Ensemble: vocal two (ens: vc2)
  VocalOne, VocalTwo string
  // Site letter index
  AlphaLink string
}

var reCleanTit = regexp.MustCompile(`[^- \pL\d]+`)

func scoreFile(tit, id string) string {
  clean := reCleanTit.ReplaceAllLiteralString(tit, "")
  kebab := strings.ReplaceAll(clean, " ", "-")
  return fmt.Sprintf("%s-%s", kebab, id)
}

func lyricsFile(tit string) string {
  clean := reCleanTit.ReplaceAllLiteralString(tit, "")
  kebab := strings.ReplaceAll(clean, " ", "-")
  return kebab + ".ly"
}

var reCleanInitials = regexp.MustCompile(`–?\pL+\.`)

func composer(piece *Piece) string {
  lastName := cmp.Or(piece.Com, piece.Arr)
  clean := reCleanInitials.ReplaceAllString(lastName, "")
  return strings.TrimSpace(clean)
}

func (p *Piece) augment() {
  // Subtitle (sub)
  sub, exists := pieceSub[p.Sub]
  if exists {
    p.Sub = sub
  }
  // Arrangement type (art)
  if p.Arr != "" {
    if p.Art == "" {
      p.Art = Arrangement // Default: arrangement
    }
    p.UkrArt = pieceArt[p.Art]
  }
  // License (lcs)
  if p.Lcs == "" {
    p.Lcs = Copyleft // Default: copyleft
  }
  // Ensemble (ens)
  if p.Ens == "" {
    p.Ens = Solo // Default: solo
  }
  // Score file
  if p.Gnr == Study {
    p.File = scoreFile(p.Tit + " " + composer(p), p.ID)
  } else {
    p.File = scoreFile(p.Tit, p.ID)
  }
}

func (p *Piece) project(name string) []string {
  switch name {
  case "tit":
    return []string{p.Tit}
  case "com":
    return []string{p.Com}
  case "arr":
    return []string{p.Arr}
  case "art":
    return []string{p.Art}
  case "aut":
    return []string{p.Aut}
  case "lcs":
    return []string{p.Lcs}
  case "org":
    return []string{p.Org}
  case "sty":
    return []string{p.Sty}
  case "gnr":
    return []string{p.Gnr}
  case "ton":
    return p.Ton
  case "frm":
    return p.Frm
  case "bss":
    return p.Bss
  case "lvl":
    return []string{p.Lvl}
  case "ens":
    return []string{p.Ens}
  }
  return nil
}

func (p *Piece) describe() {
  var desc []string
  // Origin (org), style (sty), genre (gnr)
  desc = append(
    desc, pieceDesc[p.Org], pieceDesc[p.Sty], pieceDesc[p.Gnr],
  )
  // Study left hand, right hand form (frm, bss)
  if p.Gnr == Study {
    var frmBss []string
    frmBss = append(frmBss, p.Frm...)
    frmBss = append(frmBss, p.Bss...)
    if hasScale(frmBss) {
      desc = append(desc, "Гами.")
    }
    if hasArpeggio(frmBss) {
      desc = append(desc, "Арпеджіо.")
    }
    if hasInterval(frmBss) {
      desc = append(desc, "Інтервали.")
    }
    if hasChord(frmBss) {
      desc = append(desc, "Акорди.")
    }
    if hasPolyphony(frmBss) {
      desc = append(desc, "Поліфонія.")
    }
    if hasPolyrhythm(frmBss) {
      desc = append(desc, "Поліритмія.")
    }
    if hasOrnament(frmBss) {
      desc = append(desc, "Орнамент.")
    }
  }
  // Bass (bss)
  for _, bss := range []string{FreeBass, PureBass, StradellaBass}{
    if slices.Contains(p.Bss, bss) {
      desc = append(desc, pieceDesc[bss])
    }
  }
  // Level (lvl)
  desc = append(desc, pieceDesc[p.Lvl])
  p.Desc = strings.Join(desc, " ")
}

var (
  reID = regexp.MustCompile(`^[a-z0-9]{4}$`)
  reArt = regexp.MustCompile(`^(?:arr|ipr|hrm)$`)
  reLcs = regexp.MustCompile(`^(?:cpl|cpr)$`)
  reOrg = regexp.MustCompile(
    `^(?:ukr|rus|blr|hun|mda|pol|cze|svk|svn|lva|ltu|est|aut|deu|dnk|fra|swe)$`,
  )
  reSty = regexp.MustCompile(`^(?:flk|cus|cls)$`)
  reGnr = regexp.MustCompile(
    `^(?:sng|chd|lul|ves|kol|pry|rmc|mil` +
    `|dnc|plk|mzr|qdr|men|koz|gop|vls|tng|mrc` +
    `|pie|inv|can|pre|gyp|stu)$`,
  )
  reTon = regexp.MustCompile(`^[a-g](?:es|is)?m[ij]$`)
  reFrm = regexp.MustCompile(
    `^(?:mel|var|scl|seq|cro|arp|lng|srt|brk|in[2-8]|cr[57]|vo[23]` +
    `|tu[356]|syn|dot|rep|tre|acc|mor|gru|tri|gli|cad|fi1|fi5|jmp` +
    `|frb|pub|stb)$`,
  )
  reLvl = regexp.MustCompile(`^(?:el|in|pr|vi)[abc]$`)
  reEns = regexp.MustCompile(`^(?:sol|duo|vc1|vc2)$`)
  reMixedAlpha = regexp.MustCompile(`[a-zA-Z]\p{Cyrillic}|\p{Cyrillic}[a-zA-Z]`)
)

func (p *Piece) check() error {
  if !reID.MatchString(p.ID) {
    return fmt.Errorf("%s: invalid piece ID: %s", p.ID, p.ID)
  }
  if p.Tit == "" {
    return fmt.Errorf("%s: empty piece title", p.ID)
  }
  if p.Art != "" && !reArt.MatchString(p.Art) {
    return fmt.Errorf("%s: invalid arrangement type: %s", p.ID, p.Art)
  }
  if !reLcs.MatchString(p.Lcs) {
    return fmt.Errorf("%s: invalid license: %s", p.ID, p.Lcs)
  }
  if p.Src == "" {
    return fmt.Errorf("%s: empty piece source", p.ID)
  }
  if !reOrg.MatchString(p.Org) {
    return fmt.Errorf("%s: invalid origin: %s", p.ID, p.Org)
  }
  if !reSty.MatchString(p.Sty) {
    return fmt.Errorf("%s: invalid style: %s", p.ID, p.Sty)
  }
  if !reGnr.MatchString(p.Gnr) {
    return fmt.Errorf("%s: invalid genre: %s", p.ID, p.Gnr)
  }
  for _, ton := range p.Ton {
    if !reTon.MatchString(ton) {
      return fmt.Errorf("%s: invalid tonality: %s", p.ID, ton)
    }
  }
  for _, frm := range p.Frm {
    if !reFrm.MatchString(frm) {
      return fmt.Errorf("%s: invalid form: %s", p.ID, frm)
    }
  }
  for _, bss := range p.Bss {
    if !reFrm.MatchString(bss) {
      return fmt.Errorf("%s: invalid bass: %s", p.ID, bss)
    }
  }
  if !reLvl.MatchString(p.Lvl) {
    return fmt.Errorf("%s: invalid level: %s", p.ID, p.Lvl)
  }
  if !reEns.MatchString(p.Ens) {
    return fmt.Errorf("%s: invalid ensemble: %s", p.ID, p.Ens)
  }
  for _, text := range []string{p.Tit, p.Sub, p.Com, p.Arr, p.Aut, p.Lyr} {
    if reMixedAlpha.MatchString(text) {
      return fmt.Errorf("%s: mixed Cyrillic and Latin letters: %s", p.ID, text)
    }
  }
  return nil
}

func bass(bss []string) string {
  // Bass priority: frb, pub, stb
  if slices.Contains(bss, FreeBass) {
    return FreeBass
  }
  if slices.Contains(bss, PureBass) {
    return PureBass
  }
  return StradellaBass
}

func (p *Piece) print(w io.Writer) {
  tit := p.Tit
  com := fmt.Sprintf("%s %s%s", p.Com, p.UkrArt, p.Arr)
  com = strings.TrimSpace(com)
  titLen, comLen := len([]rune(tit)), len([]rune(com))
  maxTit := 53 - comLen
  if titLen > maxTit {
    tit = string([]rune(tit)[:maxTit - 1]) + "…"
    titLen = maxTit
  }
  spaceLen := 53 - titLen - comLen
  _, _ = fmt.Fprintf(
    w, "%s %s %s %s %s %s %s %s %s\n",
    Green("%s", p.ID),
    Yellow("%s", tit),
    strings.Repeat(" ", spaceLen),
    Blue("%s", com),
    YellowLight("%s", p.Org),
    GreenLight("%s", p.Sty),
    GreenLight("%s", p.Gnr),
    RedLight("%s", bass(p.Bss)),
    BlueLight("%s", p.Lvl),
  )
}
