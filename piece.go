package bayanguru

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/volodymyrprokopyuk/bayanguru/cli/catalog"
	"go.yaml.in/yaml/v3"
)

var metaSub = map[string]string{
  // Piece subtitle (sub)
  "ukrfs": "Українська народна пісня",
  "ukrfsvar": "Варіації на тему української народної пісні",
  "ukrfd": "Український народний танець",
  "rusfs": "Російська народна пісня",
  "rusfsvar": "Варіації на тему російської народної пісні",
  "rusfd": "Російський народний танець",
  "blrfs": "Білоруська народна пісня",
  "blrfd": "Білоруський народний танець",
  "hunfs": "Угорська народна пісня",
  "hunfd": "Угорський народний танець",
  "mdafs": "Молдавська народна пісня",
  "mdafd": "Молдавський народний танець",
  "roufs": "Румуньска народна пісня",
  "roufd": "Румунський народний танець",
  "polfs": "Польська народна пісня",
  "polfd": "Польський народний танець",
  "czefs": "Чеська народна пісня",
  "czefd": "Чеський народний танець",
  "svkfs": "Словацька народна пісня",
  "svkfd": "Словацький народний танець",
  "stu": "Етюд",
  // Piece arrangement type (art)
  "arr": "Обр. ", // обробка = arrangement (default)
  "ipr": "Пер. ", // переклад = interpretation
  "hrm": "Гарм. ", // гармонізація = harmonization
}

var metaDesc = map[string]string{
  // Origin
  "ukr": "Укр.",
  "rus": "Рос.",
  "blr": "Біл.",
  "hun": "Угор.",
  "mda": "Мол.",
  "pol": "Пол.",
  "cze": "Чес.",
  "svk": "Слов.",
  "svn": "Слов.",
  "lva": "Лат.",
  "ltu": "Лит.",
  "est": "Ест.",
  "aut": "Авст.",
  "deu": "Нім.",
  "dnk": "Дац.",
  "fra": "Фран.",
  "swe": "Швед.",
  // Style
  "flk": "нар.",
  "cus": "авт.",
  "cls": "клас.",
  // Genre
  "sng": "пісня.",
  "chd": "дитяча пісня.",
  "lul": "колискова.",
  "ves": "веснянка.",
  "kol": "колядка.",
  "pry": "коломийка.",
  "rmc": "романс.",
  "mil": "віськ. пісня.",
  "dnc": "танець.",
  "plk": "полька.",
  "mzr": "мазурка.",
  "qdr": "кадриль.",
  "men": "менует.",
  "koz": "козачок.",
  "gop": "гопак.",
  "vls": "вальс.",
  "tng": "танго.",
  "mrc": "марш.",
  "pie": "п'єса.",
  "inv": "інвенція.",
  "can": "санон.",
  "pre": "прелюдія.",
  "gyp": "циг. п'єса.",
  "stu": "етюд.",
  // Bass
  "frb": "Виборна система.",
  "stb": "Готовий акорд.",
  "pub": "Чистий бас.",
  // Level
  "ela": "Рівень простий A",
  "elb": "Рівень простий B",
  "elc": "Рівень простий C",
  "ina": "Рівень середній A",
  "inb": "Рівень середній B",
  "inc": "Рівень середній C",
  "pra": "Рівень складний A",
  "prb": "Рівень складний B",
  "prc": "Рівень складний C",
  "via": "Рівень віртуозний A",
  "vib": "Рівень віртуозний B",
  "vic": "Рівень віртуозний C",
}

func FormQuery(form, query []string) bool {
  return slices.ContainsFunc(form, func(frm string) bool {
    return slices.Contains(query, frm)
  })
}

func FrmScale(frm []string) bool {
  scl := []string{"scl", "seq", "cro"}
  return FormQuery(frm, scl)
}

func FrmArpeggio(frm []string) bool {
  arp := []string{"arp", "lng", "srt", "brk"}
  return FormQuery(frm, arp)
}

func FrmInterval(frm []string) bool {
  inv := []string{"in3", "in4", "in5", "in6", "in7", "in8"}
  return FormQuery(frm, inv)
}

func FrmChord(frm []string) bool {
  crd := []string{"cr5", "cr7"}
  return FormQuery(frm, crd)
}

func FrmPolyphony(frm []string) bool {
  pph := []string{"vo2", "vo3"}
  return FormQuery(frm, pph)
}

func FrmPolyrhythm(frm []string) bool {
  prh := []string{"syn", "tu3", "tu5", "tu6"}
  return FormQuery(frm, prh)
}

func FrmOrnament(frm []string) bool {
  orn := []string{"tre", "acc", "mor", "gru", "tri", "gli", "cad"}
  return FormQuery(frm, orn)
}

func FrmLeftHand(frm []string) bool {
  return slices.Contains(frm, "pub")
}

var reCleanTit = regexp.MustCompile(`[^- \pL\d]+`)

func scoreFile(tit, id string) string {
  tit = strings.ReplaceAll(
    reCleanTit.ReplaceAllLiteralString(tit, ""), " ", "-",
  )
  return fmt.Sprintf("%s-%s", tit, id)
}

func lyricsFile(tit string) string {
  tit = strings.ReplaceAll(
    reCleanTit.ReplaceAllLiteralString(tit, ""), " ", "-",
  )
  return tit + ".ly"
}

type StrSlice []string

func (ss *StrSlice) UnmarshalYAML(node *yaml.Node) error {
  var slc []string
  err := node.Decode(&slc) // Try decoding a string slice
  if err != nil {
    var str string
    err := node.Decode(&str) // Try decoding a single string
    if err != nil {
      return err
    }
    *ss = []string{str} // Convert the single string into a string slice
    return nil
  }
  *ss = slc // Return the string slice
  return nil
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

  Ton StrSlice `yaml:"ton"`
  Frm StrSlice `yaml:"frm"`
  Bss StrSlice `yaml:"bss"`

  Lvl string `yaml:"lvl"`
  Ens string `yaml:"ens"`
  // none prevents automatic Lyrics for this piece
  // Lyrics2 overrides automatic Lyrics with Lyrics2
  Lyr string `yaml:"lyr"`

  Desc string // Website catalog and piece view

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
  // publish
  AlphaLink string
}

func bass(bss []string) string {
  for _, b := range []string{"frb", "pub", "stb"} { // Bass priority
    if slices.Contains(bss, b) {
      return b
    }
  }
  return "___"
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
    catalog.GreenTit("%s", p.ID),
    catalog.YellowTit("%s", tit),
    strings.Repeat(" ", spaceLen),
    catalog.BlueTit("%s", com),
    catalog.YellowSub("%s", p.Org),
    catalog.GreenSub("%s", p.Sty),
    catalog.GreenSub("%s", p.Gnr),
    catalog.RedSub("%s", bass(p.Bss)),
    catalog.BlueSub("%s", p.Lvl),
  )
}

var reCleanStudyComposer = regexp.MustCompile(`.?\pL\.`)

func (p *Piece) addMeta() {
  // sub
  sub, exists := metaSub[p.Sub]
  if exists {
    p.Sub = sub
  }
  // art
  if p.Arr != "" {
    if p.Art == "" {
      p.Art = "arr" // Default: arrangement
    }
    p.UkrArt = metaSub[p.Art]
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
    desc, metaDesc[p.Org], metaDesc[p.Sty], metaDesc[p.Gnr],
  )
  // Bass
  for _, bss := range []string{"frb", "stb", "pub"}{
    if slices.Contains(p.Bss, bss) {
      desc = append(desc, metaDesc[bss])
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
  desc = append(desc, metaDesc[p.Lvl])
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
    `|stb|pub|frb$`,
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
