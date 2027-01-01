package bayanguru

import (
	"errors"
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
    PlayedFile, os.O_WRONLY | os.O_CREATE, 0o644,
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
  if len(opt.queries) > 0 {
    queryErr := queryPieces(pieceMap, opt.queries)
    if queryErr != nil {
      return queryErr
    }
  }
  // Pieces filter played
  if !opt.ignorePlayed {
    filterErr := filterPlayed(pieceMap)
    if filterErr != nil {
      return filterErr
    }
  }
  // Pieces sort
  var pieces []*Piece
  for _, piece := range pieceMap {
    pieces = append(pieces, piece)
  }
  if opt.sort == "rnd" {
    shufflePieces(pieces)
  } else if opt.sort != "" {
    sortPieces(pieces, sortMap[opt.sort])
  }
  // Pieces list and play
  for _, piece := range pieces {
    piece.print(os.Stdout)
    if !opt.list {
      // Piece open
      openErr := openPiece(piece)
      if openErr != nil {
        return openErr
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
