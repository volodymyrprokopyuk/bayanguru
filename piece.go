package bayanguru

import (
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
  // ens: sol
  RightHand, LeftHand string
  // ens: duo
  RightHandOne, LeftHandOne string
  RightHandTwo, LeftHandTwo string
  // ens: vc1
  Vocal string
  Lyrics string
  // ens: vc2
  VocalOne, VocalTwo string
  // Publish
  AlphaLink string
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

var reCleanStudyComposer = regexp.MustCompile(`.?\pL\.`)

func (p *Piece) addMeta() {
  // sub
  sub, exists := pieceSub[p.Sub]
  if exists {
    p.Sub = sub
  }
  // art
  if p.Arr != "" {
    if p.Art == "" {
      p.Art = Arrangement // Default: arrangement
    }
    p.UkrArt = pieceSub[p.Art]
  }
  // lcs
  if p.Lcs == "" {
    p.Lcs = "cpl" // Default: copyleft
  }
  // ens
  if p.Ens == "" {
    p.Ens = "sol" // Default: solo
  }
  // desc
  p.Desc = p.description()
  // file
  if p.Gnr == "stu" {
    com := reCleanStudyComposer.ReplaceAllLiteralString(p.Com, "")
    p.File = scoreFile(p.Tit + com, p.ID)
  } else {
    p.File = scoreFile(p.Tit, p.ID)
  }
  p.LyricsFile = lyricsFile(p.Tit)
}

func (p *Piece) description() string {
  desc := make([]string, 10)
  // Origin, style, genre
  desc = append(
    desc, pieceDesc[p.Org], pieceDesc[p.Sty], pieceDesc[p.Gnr],
  )
  // Bass
  for _, bss := range []string{"frb", "stb", "pub"}{
    if slices.Contains(p.Bss, bss) {
      desc = append(desc, pieceDesc[bss])
    }
  }
  // Study form
  if p.Gnr == "stu" { //nolint:goconst,gocritic
    frm := append([]string{}, p.Frm...)
    frm = append(frm, p.Bss...)
    if FrmScale(frm) {
      desc = append(desc, "Гами.")
    }
    if FrmArpeggio(frm) {
      desc = append(desc, "Арпеджіо.")
    }
    if FrmInterval(frm) {
      desc = append(desc, "Інтревали.")
    }
    if FrmChord(frm) {
      desc = append(desc, "Акорди.")
    }
    if FrmPolyphony(frm) {
      desc = append(desc, "Поліфонія.")
    }
    if FrmPolyrhythm(frm) {
      desc = append(desc, "Поліритмія.")
    }
    if FrmOrnament(frm) {
      desc = append(desc, "Орнамент.")
    }
    if FrmLeftHand(frm) {
      desc = append(desc, "Ліва рука.")
    }
  }
  // Level
  desc = append(desc, pieceDesc[p.Lvl])
  return strings.Join(desc, " ")
}

var (
  reID = regexp.MustCompile(`^[a-z0-9]{4}$`)
  reArt = regexp.MustCompile(`^arr|ipr|hrm$`)
  reLcs = regexp.MustCompile(`^cpl|cpr$`)
  reOrg = regexp.MustCompile(
    `^ukr|rus|blr|hun|mda|pol|cze|svk|svn|lva|ltu|est|aut|deu|dnk|fra|swe$`,
  )
  reSty = regexp.MustCompile(`^flk|cus|cls$`)
  reGnr = regexp.MustCompile(
    `^sng|chd|lul|ves|kol|pry|rmc|mil` +
    `|dnc|plk|mzr|qdr|men|koz|gop|vls|tng|mrc` +
    `|pie|inv|can|pre|gyp|stu$`,
  )
  reTon = regexp.MustCompile(`^[a-g](?:es|is)?m[ij]$`)
  reFrm = regexp.MustCompile(
    `^mel|var|vo[23]|scl|seq|cro|arp|lng|srt|brk|in[2-8]|cr[57]` +
    `|syn|tu[356]|dot|rep|tre|acc|mor|gru|tri|gli|cad|fi1|fi5|jmp` +
    `|frb|pub|stb$`,
  )
  reLvl = regexp.MustCompile(`^(?:el|in|pr|vi)[abc]$`)
  reEns = regexp.MustCompile(`^sol|duo|vc1|vc2$`)
)

func (p *Piece) check() error {
  if !reID.MatchString(p.ID) {
    return fmt.Errorf("%s: invalid id", p.ID)
  }
  if p.Art != "" && !reArt.MatchString(p.Art) {
    return fmt.Errorf("%s: invalid art", p.ID)
  }
  if !reLcs.MatchString(p.Lcs) {
    return fmt.Errorf("%s: invalid lcs", p.ID)
  }
  if !reOrg.MatchString(p.Org) {
    return fmt.Errorf("%s: invalid org", p.ID)
  }
  if !reSty.MatchString(p.Sty) {
    return fmt.Errorf("%s: invalid sty", p.ID)
  }
  if !reGnr.MatchString(p.Gnr) {
    return fmt.Errorf("%s: invalid gnr", p.ID)
  }
  for _, ton := range p.Ton {
    if !reTon.MatchString(ton) {
      return fmt.Errorf("%s: invalid ton", p.ID)
    }
  }
  for _, frm := range p.Frm {
    if !reFrm.MatchString(frm) {
      return fmt.Errorf("%s: invalid frm", p.ID)
    }
  }
  for _, bss := range p.Bss {
    if !reFrm.MatchString(bss) {
      return fmt.Errorf("%s: invalid bss", p.ID)
    }
  }
  if !reLvl.MatchString(p.Lvl) {
    return fmt.Errorf("%s: invalid lvl", p.ID)
  }
  if !reEns.MatchString(p.Ens) {
    return fmt.Errorf("%s: invalid ens", p.ID)
  }
  return nil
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
