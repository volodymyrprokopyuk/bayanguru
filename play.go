package bayanguru

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type playOpt struct {
  ids []string
  queries map[string]string
  sort string
  list bool
  ignorePlayed bool
}

func filterPlayed(pieceMap map[string]*Piece) error {
  data, err := os.ReadFile(PlayedFile)
  if err != nil && !errors.Is(err, os.ErrNotExist) {
    return err
  }
  for id := range strings.FieldsSeq(string(data)) {
    delete(pieceMap, id)
  }
  return nil
}

func openPiece(piece *Piece) error {
  piecePDF := filepath.Join(PieceDir, piece.File + ".pdf")
  return exec.Command("xdg-open", piecePDF).Run()
}

func trackPlayed(pieceID string) error {
  file, err := os.OpenFile(
    PlayedFile, os.O_CREATE | os.O_WRONLY | os.O_APPEND, 0o644,
  )
  if err != nil {
    return err
  }
  _, err = file.WriteString(pieceID + "\n")
  if err != nil {
    _ = file.Close()
    return err
  }
  return file.Close()
}

func play(opt *playOpt) error {
  // Pieces read (always full catalog)
  pieceMap, err := readPieces("")
  if err != nil {
    return err
  }
  // Pieces query
  err = queryPieces(pieceMap, opt.queries)
  if err != nil {
    return err
  }
  // Pieces filter played, except when explicit IDs
  if !opt.ignorePlayed && len(opt.ids) == 0 {
    filterErr := filterPlayed(pieceMap)
    if filterErr != nil {
      return filterErr
    }
  }
  // Pieces query by ID
  pieces, err := queryPiecesByID(pieceMap, opt.ids)
  if err != nil {
    return err
  }
  if len(pieces) == 0 {
    fmt.Printf("%s\n", YellowLight("no pieces to play"))
    return nil
  }
  // Pieces sort
  if opt.sort == "rnd" {
    shufflePieces(pieces)
  } else if opt.sort != "" {
    sortPieces(pieces, sortMap[opt.sort])
  } else if len(opt.ids) == 0 {
    sortPieces(pieces, sortByTit) // Default sort by title
  }
  // Pieces list and play
  for _, piece := range pieces {
    piece.print(os.Stdout)
    if !opt.list {
      // Piece open
      openErr := openPiece(piece)
      if openErr != nil {
        return fmt.Errorf("%s: %w", piece.ID, openErr)
      }
      // Piece track played
      if !opt.ignorePlayed {
        trackErr := trackPlayed(piece.ID)
        if trackErr != nil {
          return trackErr
        }
      }
    }
  }
  return nil
}
