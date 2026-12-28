package bayanguru

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type lyLine struct {
  num int
  text string
}

func rawLines(pieceFile string) ([]lyLine, error) {
  data, err := os.ReadFile(pieceFile)
  if err != nil {
    return nil, err
  }
  num := 1
  var lines []lyLine
  for line := range strings.SplitSeq(string(data), "\n") {
    lines = append(lines, lyLine{num: num, text: line})
    num++
  }
  return lines, nil
}

var (
  reClefOttava = regexp.MustCompile(
    `(\S*) (?:\\clef (?:treble|bass)|\\ottava #\d) (\S*)`,
  )
  reNoteOrChord = regexp.MustCompile(`^<?[a-g]`)
  reChordEnd = regexp.MustCompile(`[a-g](?:es|is){0,2}[',]*>`)
)

func lintClefOttavaOctaveCheck(lines []lyLine) []lyLine {
  var errs []lyLine
  for _, line := range lines {
    clean := strings.ReplaceAll(line.text, " | ", " ")
    match := reClefOttava.FindAllStringSubmatch(clean, -1)
    for _, group := range match {
      left, all, right := group[1], group[0], group[2]
      if (reNoteOrChord.MatchString(left) &&
        !strings.Contains(left, "=") &&
        !reChordEnd.MatchString(left)) ||
        (reNoteOrChord.MatchString(right) &&
          !strings.Contains(right, "=")) {
        errs = append(errs, lyLine{num: line.num, text: all})
      }
    }
  }
  return errs
}

var reBassIndicator = regexp.MustCompile(`(?:st|pu|fr)Bass`)

func lintBassIndicatorCheck(lines []lyLine) []lyLine {
  for _, line := range lines {
    if reBassIndicator.MatchString(line.text) {
      return nil
    }
  }
  return []lyLine{{num: len(lines), text: "missing bass indicator"}}
}

func wordSet(words string) map[string]bool {
  set := map[string]bool{}
  for word := range strings.FieldsSeq(words) {
    set[word] = true
  }
  return set
}

var (
  reTempo = regexp.MustCompile(`\\tempo (?:"([^"]+)"|(\w+))`)
  tempoWords = wordSet(`
    grave largo larghetto lento adagio andante andantino moderato
    allegretto allegro vivace vivo presto prestissimo
    agitato animato appassionato brillante cantabile comodo dolce energico
    espressivo giocoso giusto grazioso largamente leggiero maestoso marcato
    mesto pesante risoluto rubato scherzando semplice sostenuto tranquillo
    accelerando stringendo mosso moto tempo i l'istesso
    a assai con di ma meno molto non più poco quasi sempre tanto troppo
    anima brio fuoco spirito
    marcia mazurka minuetto polacca polka valse
  `)
)

func lintTempoSpelling(lines []lyLine) []lyLine {
  var errs []lyLine
  for _, line := range lines {
    for _, match := range reTempo.FindAllStringSubmatch(line.text, -1) {
      for word := range strings.FieldsSeq(match[1] + match[2]) {
        if !tempoWords[strings.ToLower(word)] {
          errs = append(errs, lyLine{num: line.num, text: word})
        }
      }
    }
  }
  return errs
}

var (
  reExcludeLine = regexp.MustCompile(strings.Join([]string{
    `^{{ define "\w+" }}$`,
    `^{{ end }}$`,
    `^\\accidentalStyle [-\w]+$`,
    `^\\relative {$|^}$`,
    `^\\lyr(?:One|Two|Three)Col`,
    `^\\(?:noPageBreak|pageBreak)`,
    `^ +{{ template "\w+" }}$`,
    `^ +\\tempo (?:\w+|"[^"]+")$`,
    `^ +\\clef (?:treble|bass)$`,
    `^ +\\key \w+ \\(?:major|minor)$`,
    `^ +\\time \d+/\d+$`,
    `^ +\\meter(?: Voice)? \d+/\d+`,
    `^ +\\repeat (?:volta|segno) \d {$|^ +}$`,
    `^ +\\alternative {$`,
    `^ +\\volta \d {$|^ +\\volta \d$`,
    `^ +\\(?:duo|trio) {$|^ +} {$`,
    `^ +\\set \w`,
    `^ +\\[-\w]+$`,
    ` \\section `,
    `font-size`}, "|"),
  )
  reRemoveKnownCmd = regexp.MustCompile(strings.Join([]string{
    `{{ template "[^"]+" (?:}})?`,
    `\\clef (?:treble|bass)`,
    `\\(?:partial|volta|rep) \d+`,
    `\\(?:tuplet|time) \d+/\d+`,
    `\\fixed c'?`,
    `\\(?:hide|omit) \S+`,
    `D\.C\. al`, `e poi`, `al Fine`, `\\fp`} , "|"),
  )
  reRemoveOtherCmd = regexp.MustCompile(` \\[-\w]+`)
  reHasMusic = regexp.MustCompile(`[a-g]`)
)

func cleanLines(raw []lyLine) []lyLine {
  var lines []lyLine
  for _, line := range raw {
    if !reExcludeLine.MatchString(line.text) {
      clean := reRemoveKnownCmd.ReplaceAllLiteralString(line.text, "")
      clean = reRemoveOtherCmd.ReplaceAllLiteralString(clean, "")
      clean = strings.Trim(clean, " ")
      if clean != "" && reHasMusic.MatchString(clean) {
        lines = append(lines, lyLine{num: line.num, text: clean})
      }
    }
  }
  return lines
}

var (
  reFirstNote = regexp.MustCompile(
    `^[a-g]\S*|` + // First note
    `^<[a-g][^>]+>\S*`, // First chord
  )
  reOctaveCheck = regexp.MustCompile(
    `^[a-g](?:es|is){0,2}[,']*=[,']*\d+|` + // Valid first note
    `^<[a-g](?:es|is){0,2}[,']*=[^>]+>\d+|` + // Valid first chord
    `^[a-g](?:es|is){0,2}[+@Mm7d]`, // Valid Stradella chord (no octave check)
  )
)

func lintFirstNoteOctaveCheck(lines []lyLine) []lyLine {
  var errs []lyLine
  for _, line := range lines {
    fstNote := reFirstNote.FindString(line.text)
    if fstNote != "" {
      if !reOctaveCheck.MatchString(fstNote) {
        errs = append(errs, lyLine{num: line.num, text: fstNote})
      }
    }
  }
  return errs
}

var reNewContext = regexp.MustCompile(
  "(?:{ |w `)[a-g]\\S*|" + // First note in new context
  "(?:{ |w `)<[a-g][^>]+>\\S*", // First chord in new context
)

func lintNewContextOctaveCheck(lines []lyLine) []lyLine {
  var errs []lyLine
  for _, line := range lines {
    fstNote := reNewContext.FindString(line.text)
    if fstNote != "" {
      if !reOctaveCheck.MatchString(strings.TrimLeft(fstNote, "{ w`")) {
        errs = append(errs, lyLine{num: line.num, text: fstNote})
      }
    }
  }
  return errs
}

var reBarCheck = regexp.MustCompile(
  `(?:\||"\|\|"|"\|\.")(?: })?$|` + // | or | }
  "(?:`|" + `}}|%)$`, // ` or }} or %
)

func lintLineEndBarCheck(lines []lyLine) []lyLine {
  var errs []lyLine
  for _, line := range lines {
    if !reBarCheck.MatchString(line.text) {
      suffix := 0
      if len(line.text) > 4 {
        suffix = len(line.text) - 4
      }
      errs = append(errs, lyLine{num: line.num, text: line.text[suffix:]})
    }
  }
  return errs
}

var (
  reNoteChord = regexp.MustCompile(
    `\b[a-g]\S*|` + // First note
    `<[a-g][^>]+>\S*`, // First chord
  )
  reNoteComponents = regexp.MustCompile(
    `(?:^[a-g](?:es|is){0,2}[,']{0,4}=?[,']{0,4}` + // Either note
    `|^<[a-g][^>]+>` + // Or chord
     // Or Stradella chord
    `|^(?:[a-g](?:es|is){0,2}\+)?[a-g](?:es|is){0,2}@?[Mm7d]!?)` +
    `\d{0,2}\.{0,2}[\[\]]?` + // Duration + beaming
    `(?:[_^]?\\?[()]|[_^]?~){0,2}` + // Slurs + ties
    `(?:-[-.>!]){0,2}` + // Articulations
    `(?:\\[ms]?[pf]{1,3})?` + // Dynamic
    `(?:\\[<>])?` + // Hairpin
    `(?:[-^_]\\\w+){0,2}` + // Markup
    `$`)
)

func lintNoteComponentOrder(lines []lyLine) []lyLine {
  var errs []lyLine
  for _, line := range lines {
    notes := reNoteChord.FindAllString(line.text, -1)
    for _, note := range notes {
      note = strings.ReplaceAll(note, "`)", "")
      note = strings.ReplaceAll(note, "`", "")
      if !reNoteComponents.MatchString(note) {
        errs = append(errs, lyLine{num: line.num, text: note})
      }
    }
  }
  return errs
}

var (
  reBoundChord = regexp.MustCompile(`@[Mm7d]\S* `)
  reNoteDuration = regexp.MustCompile(
    `^\S+[123468]|` + // Next note with duration
    `^[.<][a-g]`, // Skip {{ .a }}, <c e>8
  )
)

func lintDurationAfterBoundChord(lines []lyLine) []lyLine {
  var errs []lyLine
  for _, line := range lines {
    chords := reBoundChord.FindAllStringIndex(line.text, -1)
    for _, idx := range chords {
      chord := line.text[idx[0]:idx[1]]
      nextNote := line.text[idx[1]:]
      nextNote = strings.TrimLeft(nextNote, " {|}%")
      if nextNote != "" && !reNoteDuration.MatchString(nextNote) {
        errs = append(errs, lyLine{num: line.num, text: chord})
      }
    }
  }
  return errs
}

func printErrors(w io.Writer, title string, errs []lyLine) {
  _, _ = fmt.Fprintf(w, "%s\n", YellowLight("%s", title))
  for _, err := range errs {
    _, _ = fmt.Fprintf(
      w, "%s %s\n", BlueLight("%3d:", err.num), RedLight("%s", err.text),
    )
  }
}

func lintPiece(w io.Writer, piece *Piece) error {
  pieceFile := filepath.Join(SourceDir, piece.Src, piece.File + ".ly")
  _, _ = fmt.Fprintf(
    w, "%s %s\n", Blue("lint"), BlueLight("%s", pieceFile),
  )
  hasError := false
  raw, err := rawLines(pieceFile)
  if err != nil {
    return err
  }
  errs := lintClefOttavaOctaveCheck(raw)
  if len(errs) > 0 {
    printErrors(w, "* Missing octave checks around clef or ottava", errs)
    hasError = true
  }
  errs = lintBassIndicatorCheck(raw)
  if len(errs) > 0 {
    printErrors(w, "* Missing bass indicator", errs)
    hasError = true
  }
  errs = lintTempoSpelling(raw)
  if len(errs) > 0 {
    printErrors(w, "* Unknown tempo word", errs)
    hasError = true
  }
  clean := cleanLines(raw)
  errs = lintFirstNoteOctaveCheck(clean)
  if len(errs) > 0 {
    printErrors(w, "* Missing first note octave check or duration", errs)
    hasError = true
  }
  errs = lintNewContextOctaveCheck(clean)
  if len(errs) > 0 {
    printErrors(w, "* Missing new context octave check or duration", errs)
    hasError = true
  }
  errs = lintLineEndBarCheck(clean)
  if len(errs) > 0 {
    printErrors(w, "* Missing line end bar check", errs)
    hasError = true
  }
  errs = lintNoteComponentOrder(clean)
  if len(errs) > 0 {
    printErrors(w, `* Unordered note components c'='4[(-.\mf\<^\tRit`, errs)
    hasError = true
  }
  errs = lintDurationAfterBoundChord(clean)
  if len(errs) > 0 {
    printErrors(w, "* Missing explicit duration after bound chord", errs)
    hasError = true
  }
  if hasError {
    return fmt.Errorf("%s: lint error", piece.ID)
  }
  return nil
}
