package bayanguru

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

func queryPiecesByID(
  pieceMap map[string]*Piece, pieceIDs []string,
) ([]*Piece, error) {
  if len(pieceIDs) == 0 {
    return slices.Collect(maps.Values(pieceMap)), nil
  }
  var pieces []*Piece
  seen := map[string]bool{}
  for _, pieceID := range pieceIDs {
    if seen[pieceID] {
      return nil, fmt.Errorf("%s: duplicate piece ID", pieceID)
    }
    seen[pieceID] = true
    piece, exist := pieceMap[pieceID]
    if !exist {
      return nil, fmt.Errorf("%s: piece ID not found", pieceID)
    }
    pieces = append(pieces, piece)
  }
  return pieces, nil
}

func queryPieces(
  pieceMap map[string]*Piece, queries map[string]string,
) error {
  // Intersection of queries: --org && --sty
  for name, query := range queries {
    // Invert of all query terms: --org ^ukr,rus => not (ukr || rus)
    query, invert := strings.CutPrefix(query, "^")
    // Union of all query terms: --org ukr,rus => ukr || rus
    query = strings.ReplaceAll(query, ",", "|")
    // Case insensitive search
    reQuery, err := regexp.Compile("(?i:" + query + ")")
    if err != nil {
      return fmt.Errorf("invalid query --%s: %w", name, err)
    }
    maps.DeleteFunc(pieceMap, func(_ string, piece *Piece) bool{
      match := slices.ContainsFunc(piece.project(name), reQuery.MatchString)
      return match == invert
    })
  }
  return nil
}

func sortByTit(piece *Piece) []string {
  // Sort studies by composer, then by title
  if piece.Gnr == Study {
    return sortByCom(piece)
  }
  // Sort by title, then by composer or arranger
  return []string{piece.Tit, composer(piece), piece.ID}
}

func sortByCom(piece *Piece) []string {
  // Sort by composer or arranger, then by title
  return []string{composer(piece), piece.Tit, piece.ID}
}

func sortByLvl(piece *Piece) []string {
  // Sort by level, then by title
  return append([]string{piece.Lvl}, sortByTit(piece)...)
}

var sortMap = map[string]func(*Piece) []string{
  "tit": sortByTit,
  "com": sortByCom,
  "lvl": sortByLvl,
}

func sortPieces(pieces []*Piece, sortKeys func(*Piece) []string) {
  collator := collate.New(language.Ukrainian)
  slices.SortFunc(pieces, func(a, b *Piece) int {
    return slices.CompareFunc(
      sortKeys(a), sortKeys(b), collator.CompareString,
    )
  })
}

func shufflePieces(pieces []*Piece) {
  rand.Shuffle(len(pieces), func(i, j int) {
    pieces[i], pieces[j] = pieces[j], pieces[i]
  })
}

func containsAny(form, query []string) bool {
  return slices.ContainsFunc(form, func(frm string) bool {
    return slices.Contains(query, frm)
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
