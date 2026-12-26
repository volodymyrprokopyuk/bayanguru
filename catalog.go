package bayanguru

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v4"
)

func listCatalogFiles(catalog string) ([]string, error) {
  entries, err := os.ReadDir(CatalogDir)
  if err != nil {
    return nil, err
  }
  var files []string
  for _, entry := range entries {
    name := entry.Name()
    if entry.Type().IsRegular() &&
      strings.HasSuffix(name, ".yaml") &&
      strings.Contains(name, catalog) &&
      name != SourceFile && name != BookFile {
      file := filepath.Join(CatalogDir, name)
      files = append(files, file)
    }
  }
  if len(files) == 0 {
    return nil, errors.New("no catalog files to process")
  }
  return files, nil
}

func readCatalogFile(name string) ([]*Piece, error) {
  data, err := os.ReadFile(name)
  if err != nil {
    return nil, err
  }
  var catalog struct {
    Pieces []*Piece `yaml:"pieces"`
  }
  err = yaml.Load(data, &catalog, yaml.WithKnownFields())
  if err != nil {
    return nil, fmt.Errorf("%s: %w", name, err)
  }
  return catalog.Pieces, nil
}

func listLyricsFiles() (map[string]bool, error) {
  entries, err := os.ReadDir(LyricsDir)
  if err != nil {
    return nil, err
  }
  files := map[string]bool{}
  for _, entry := range entries {
    name := entry.Name()
    if entry.Type().IsRegular() &&
      strings.HasSuffix(name, ".ly") {
      files[name] = true
    }
  }
  return files, nil
}

func resolveLyrics(piece *Piece) string {
  switch piece.Lyr {
  case None: // Explicit none lyrics
    return ""
  case "": // Implicit Lyrics from tit
    return lyricsFile(piece.Tit)
  default: // Explicit Lyrics2 from lyr
    return lyricsFile(piece.Lyr)
  }
}

func readPieces(catalog string) (map[string]*Piece, error) {
  // Catalog list files
  files, err := listCatalogFiles(catalog)
  if err != nil {
    return nil, err
  }
  // Lyrics list files
  lyrics, err := listLyricsFiles()
  if err != nil {
    return nil, err
  }
  pieceMap := map[string]*Piece{}
  for _, file := range files {
    // Catalog read
    pieces, err := readCatalogFile(file)
    if err != nil {
      return nil, err
    }
    for _, piece := range pieces {
      // Piece augment
      piece.augment()
      // Piece check
      checkErr := piece.check()
      if checkErr != nil {
        return nil, checkErr
      }
      // Lyrics resolve
      lyrFile := resolveLyrics(piece)
      if lyrics[lyrFile] {
        piece.LyricsFile = lyrFile
      }
      // Piece ID check uniqueness
      _, exist := pieceMap[piece.ID]
      if exist {
        return nil, fmt.Errorf("%s: piece ID already exists", piece.ID)
      }
      pieceMap[piece.ID] = piece
    }
  }
  if len(pieceMap) == 0 {
    return nil, errors.New("no pieces to process")
  }
  return pieceMap, nil
}
