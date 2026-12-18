package bayanguru

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

type playOpt struct {
  ids []string
  queries map[string]string
  sort string
  list bool
}

func filterPlayed(pieces map[string]*Piece) error {
  //nolint:gosec,gocritic
  file, err := os.OpenFile(PlayedFile, os.O_CREATE | os.O_RDONLY, 0o644)
  if err != nil {
    return err
  }
  defer func() {
    _ = file.Close()
  }()
  scanner := bufio.NewScanner(file)
  for scanner.Scan() {
    id := scanner.Text()
    delete(pieces, id)
  }
  return nil
}

func openPiece(piece *Piece) error {
  piecePDF := filepath.Join(PieceDir, piece.File + ".pdf")
  return exec.Command("xdg-open", piecePDF).Run() //nolint:gosec,gocritic
}

func addToPlayed(pieceID string) error {
  file, err := os.OpenFile( //nolint:gosec,gocritic
    PlayedFile, os.O_CREATE | os.O_WRONLY | os.O_APPEND, 0o644,
  )
  if err != nil {
    return err
  }
  defer func() {
    _ = file.Close()
  }()
  _, err = file.WriteString(pieceID + "\n")
  return err
}

func makeMatchStr(query string) (func(value string) bool, error) {
  invert := strings.HasPrefix(query, "^")
  query = strings.ReplaceAll(query, "^", "")
  query = strings.ReplaceAll(query, ",", "|") // --org ukr,rus => ukr || rus
  query = fmt.Sprintf("(?i:%s)", query) // Case insensitive
  reQuery, err := regexp.Compile(query)
  if err != nil {
    return nil, err
  }
  return func(value string) bool {
    m := reQuery.MatchString(value)
    if invert { // --org ^ukr,rus => not (ukr || rus)
      return !m
    }
    return m
  }, nil
}

func makeMatchPiece(
  queries map[string]string,
) (func(piece *Piece) bool, error) {
  ms := make([]func(piece *Piece) bool, 0, len(queries))
  for name, query := range queries {
    match, err := makeMatchStr(query)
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
  return func(piece *Piece) bool {
    for _, match := range ms { // --org && --bss
      if !match(piece) {
        return false
      }
    }
    return true
  }, nil
}

func queryPieces(
  pieces map[string]*Piece, queries map[string]string,
) error {
  match, err := makeMatchPiece(queries)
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

func SortByTit(piece *Piece) string {
  // Sort studies by composer, then by title
  if piece.Gnr == "stu" {
    return SortByCom(piece)
  }
  // Sort by title, then by composer or arranger
  return piece.Tit + SortByCom(piece)
}

func SortByCom(piece *Piece) string {
  // Sort by composer or arranger, then by title
  if len(piece.Com) > 3 {
    return string([]rune(piece.Com)[3:]) + piece.Tit
  }
  if len(piece.Arr) > 3 {
    return string([]rune(piece.Arr)[3:]) + piece.Tit
  }
  return piece.Tit
}

func SortByLvl(piece *Piece) string {
  // Sort by level, then by title
  return piece.Lvl + SortByTit(piece)
}

var sortKeys = []string{"tit", "com", "lvl", "rnd"}

var sortBy = func() map[string]func(piece *Piece) string {
  key := make(map[string]func(piece *Piece) string, 4)
  key["tit"] = SortByTit
  key["com"] = SortByCom
  key["lvl"] = SortByLvl
  return key
}()

var collator = collate.New(language.Und)

func sortPieces(pieces []*Piece, sortKey func(piece *Piece) string) {
  slices.SortStableFunc(pieces, func(a, b *Piece) int {
    return collator.CompareString(sortKey(a), sortKey(b))
  })
}

func randPieces(pieces []*Piece) {
  rand.Shuffle(len(pieces), func(i, j int) {
    pieces[i], pieces[j] = pieces[j], pieces[i]
  })
}

func arrangePieces(
  pieces map[string]*Piece, sortKey string,
) ([]*Piece, error ) {
  if !slices.Contains(sortKeys, sortKey) {
    return nil, fmt.Errorf("invalid sort key %s", sortKey)
  }
  var ps []*Piece
  for _, piece := range pieces {
    ps = append(ps, piece)
  }
  if sortKey == "rnd" {
    randPieces(ps)
  } else {
    sortPieces(ps, sortBy[sortKey])
  }
  return ps, nil
}

func play(opt *playOpt) error {
  // Pieces read
  pieces, err := readPieces("")
  if err != nil {
    return err
  }
  if len(opt.queries) > 0 {
    queryErr := queryPieces(pieces, opt.queries)
    if queryErr != nil {
      return queryErr
    }
  }
  if !opt.list {
    filterErr := filterPlayed(pieces)
    if filterErr != nil {
      return filterErr
    }
  }
  var ps []*Piece
  if opt.sort != "" {
    ps, err = arrangePieces(pieces, opt.sort)
    if err != nil {
      return err
    }
  }
  for _, piece := range ps {
    piece.print(os.Stdout)
    if !opt.list {
      err := openPiece(piece)
      if err != nil {
        return err
      }
      err = addToPlayed(piece.ID)
      if err != nil {
        return err
      }
    }
  }
  return nil
}
