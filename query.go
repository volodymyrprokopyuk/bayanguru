package bayanguru

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

func containsAny(form, query []string) bool {
  return slices.ContainsFunc(form, func(frm string) bool {
    return slices.Contains(query, frm)
  })
}

func makeQueryMatch(query string) (func(string) bool, error) {
  invert := strings.HasPrefix(query, "^")
  query = strings.ReplaceAll(query, "^", "")
  // Union of query values
  query = strings.ReplaceAll(query, ",", "|") // --org ukr,rus => ukr || rus
  query = fmt.Sprintf("(?i:%s)", query) // Case insensitive
  reQuery, err := regexp.Compile(query)
  if err != nil {
    return nil, err
  }
  match := func(subject string) bool {
    m := reQuery.MatchString(subject)
    // Global invert of query values
    if invert { // --org ^ukr,rus => not (ukr || rus)
      return !m
    }
    return m
  }
  return match, nil
}

func makePieceMatch(queries map[string]string) (func(*Piece) bool, error) {
  var ms []func(piece *Piece) bool
  for name, query := range queries {
    match, err := makeQueryMatch(query)
    if err != nil {
      return nil, err
    }
    switch name {
    case "tit":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Tit)
      })
    case "com":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Com)
      })
    case "arr":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Arr)
      })
    case "art":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Art)
      })
    case "aut":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Aut)
      })
    case "lcs":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Lcs)
      })
    case "org":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Org)
      })
    case "sty":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Sty)
      })
    case "gnr":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Gnr)
      })
    case "ton":
      ms = append(ms, func(piece *Piece) bool {
        return slices.ContainsFunc(piece.Ton, match)
      })
    case "frm":
      ms = append(ms, func(piece *Piece) bool {
        return slices.ContainsFunc(piece.Frm, match)
      })
    case "bss":
      ms = append(ms, func(piece *Piece) bool {
        return slices.ContainsFunc(piece.Bss, match)
      })
    case "lvl":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Lvl)
      })
    case "ens":
      ms = append(ms, func(piece *Piece) bool {
        return match(piece.Ens)
      })
    }
  }
  match := func(piece *Piece) bool {
    // Intersection of queries
    for _, match := range ms { // --org && --bss
      if !match(piece) {
        return false
      }
    }
    return true
  }
  return match, nil
}

func queryPieces(
  pieces map[string]*Piece, queries map[string]string,
) error {
  match, err := makePieceMatch(queries)
  if err != nil {
    return err
  }
  for id, piece := range pieces {
    if !match(piece) {
      delete(pieces, id)
    }
  }
  return nil
}

func sortByTit(piece *Piece) string {
  // Sort studies by composer, then by title
  if piece.Gnr == Study {
    return sortByCom(piece)
  }
  // Sort by title, then by composer or arranger
  return piece.Tit + sortByCom(piece)
}

func sortByCom(piece *Piece) string {
  // Sort by composer or arranger, then by title
  if len(piece.Com) > 3 {
    return string([]rune(piece.Com)[3:]) + piece.Tit
  }
  if len(piece.Arr) > 3 {
    return string([]rune(piece.Arr)[3:]) + piece.Tit
  }
  return piece.Tit
}

func sortByLvl(piece *Piece) string {
  // Sort by level, then by title
  return piece.Lvl + sortByTit(piece)
}

var sortMap = map[string]func(*Piece) string{
  "tit": sortByTit,
  "com": sortByCom,
  "lvl": sortByLvl,
}

var collator = collate.New(language.Und)

func sortPieces(pieces []*Piece, sortKey func(*Piece) string) {
  slices.SortStableFunc(pieces, func(a, b *Piece) int {
    return collator.CompareString(sortKey(a), sortKey(b))
  })
}

func shufflePieces(pieces []*Piece) {
  rand.Shuffle(len(pieces), func(i, j int) {
    pieces[i], pieces[j] = pieces[j], pieces[i]
  })
}

func hasScale(frm []string) bool {
  scl := []string{Scale, Sequence, Chromatic}
  return containsAny(frm, scl)
}

func hasArpeggio(frm []string) bool {
  arp := []string{
    Arpeggio, LongArpeggio, ShortArpeggio, BrokenArpeggio,
  }
  return containsAny(frm, arp)
}

func hasInterval(frm []string) bool {
  inv := []string{
    Interval2, Interval3, Interval4, Interval5,
    Interval6, Interval7, Interval8,
  }
  return containsAny(frm, inv)
}

func hasChord(frm []string) bool {
  crd := []string{Chord5, Chord7}
  return containsAny(frm, crd)
}

func hasPolyphony(frm []string) bool {
  pph := []string{Voice2, Voice3}
  return containsAny(frm, pph)
}

func hasPolyrhythm(frm []string) bool {
  prh := []string{
    Tuplet3, Tuplet5, Tuplet6, Syncopation,
  }
  return containsAny(frm, prh)
}

func hasOrnament(frm []string) bool {
  orn := []string{
    Repetition, Tremolo, Acciaccatura, Mordent, Grupetto,
    Trill, Glissando, Cadenza,
  }
  return containsAny(frm, orn)
}
