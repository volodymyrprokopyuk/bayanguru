package bayanguru

import (
	"fmt"
	"regexp"
	"strings"
)

var chordNames = map[string]string{
  "M": "Б",
  "m": "М",
  "7": "7",
  "d": "У",
}
var noteEnharm = map[string]string{
  "eis": "f",
  "bis": "c",
  "ces": "b",
  "fes": "e",
}

var stChords = map[string]string{
  // Sharp
  "aisM": "ais, cisis eis",
  "aism": "ais, cis eis",
  "ais7": "gis, ais, cisis",
  "aisd": "fisis, ais, cis",

  "disM": "fisis, ais, dis",
  "dism": "ais, dis fis",
  "dis7": "fisis, cis dis",
  "disd": "bis, dis fis",

  "gisM": "gis, bis, dis",
  "gism": "gis, b, dis",
  "gis7": "gis, bis, fis",
  "gisd": "gis, b, eis",

  "cisM": "gis, cis eis",
  "cism": "gis, cis e",
  "cis7": "b, cis eis",
  "cisd": "ais, cis e",

  "fisM": "ais, cis fis",
  "fism": "a, cis fis",
  "fis7": "ais, e fis",
  "fisd": "a, dis fis",
  // Natural
  "bM": "b, dis fis",
  "bm": "b, d fis",
  "b7": "a, b, dis",
  "bd": "gis, b, d",

  "eM": "gis, b, e",
  "em": "g, b, e",
  "e7": "gis, d e",
  "ed": "g, cis e",

  "aM": "a, cis e",
  "am": "a, c e",
  "a7": "g, a, cis",
  "ad": "a, c fis",

  "dM": "a, d fis",
  "dm": "a, d f",
  "d7": "c d fis",
  "dd": "b, d f",

  "gM": "g, b, d",
  "gm": "g, bes, d",
  "g7": "g, b, f",
  "gd": "g, bes, e",

  "cM": "g, e c",
  "cm": "g, c ees",
  "c7": "bes, c e",
  "cd": "a, c ees",

  "fM": "a, c f",
  "fm": "aes, c f",
  "f7": "a, ees f",
  "fd": "aes, d f",
  // Flat
  "besM": "bes, d f",
  "besm": "bes, des f",
  "bes7": "aes, bes, d",
  "besd": "g, bes, des",

  "eesM": "g, bes, ees",
  "eesm": "bes, ees ges",
  "ees7": "g, des ees",
  "eesd": "c ees ges",

  "aesM": "aes, c ees",
  "aesm": "aes, ces ees",
  "aes7": "aes, c ges",
  "aesd": "aes, ces f",

  "desM": "aes, des f",
  "desm": "aes, des fes",
  "des7": "ces des f",
  "desd": "bes, des fes",

  "gesM": "bes, des ges",
  "gesm": "beses, des ges",
  "ges7": "bes, fes ges",
  "gesd": "beses, ees ges",
}

var (
  reStNotation = regexp.MustCompile(
    `\b(?:([a-g](?:es|is|eses|isis)?[,']*)\+)?` + // [bass]
    `([a-g](?:es|is)?[,']*)(@)?` + // root + [bind]
    `([Mm7d])(!)?` + // chord + [name]
    `(\S+)?`, // [modifiers]
  )
  reCdeBass = regexp.MustCompile(`^[cde]`)
)

func lyNotation(stChord string) string {
  c := reStNotation.FindStringSubmatch(stChord)
  bass, root, bind, chord, name, mods := c[1], c[2], c[3], c[4], c[5], c[6]
  if bass != "" {
    if reCdeBass.MatchString(bass) {
      bass += ","
    } else {
      bass += ",,"
    }
  }
  if !reCdeBass.MatchString(root) {
    root += ","
  }
  rootKey := strings.TrimRight(root, ",'")
  enharmKey, exists := noteEnharm[rootKey]
  if exists {
    rootKey = enharmKey
  }
  triad := stChords[rootKey + chord]
  if name != "" {
    name = `^\markup \smaller ` + chordNames[chord]
  }
  if bass != "" {
    chord = fmt.Sprintf(`\fixed c' { <%s %s>%s%s }`, bass, triad, mods, name)
  } else {
    chord = fmt.Sprintf(`\fixed c' { <%s>%s%s }`, triad, mods, name)
  }
  if bind != "" {
    return fmt.Sprintf(
      `\afterGrace 1/4 %s { \fixed c { \once \hide Stem \parenthesize %s4 } }`,
      chord, root,
    )
  }
  return chord
}

func stradella(score string) string {
  return reStNotation.ReplaceAllStringFunc(score, lyNotation)
}
