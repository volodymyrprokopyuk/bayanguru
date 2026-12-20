package bayanguru

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v4"
)

func listCatalogFiles(query string) ([]string, error) {
  entries, err := os.ReadDir(CatalogDir)
  if err != nil {
    return nil, err
  }
  files := []string{}
  for _, entry := range entries {
    name := entry.Name()
    if entry.Type().IsRegular() &&
      strings.HasSuffix(name, ".yaml") &&
      strings.Contains(name, query) &&
      name != "sources.yaml" && name != BookFile {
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
    return nil, err
  }
  return catalog.Pieces, nil
}

func listLyricsFiles() (map[string]bool, error) {
  lyricsDir := filepath.Join(SourceDir, "lyrics")
  entries, err := os.ReadDir(lyricsDir)
  if err != nil {
    return nil, err
  }
  files := map[string]bool{}
  for _, entry := range entries {
    if entry.Type().IsRegular() &&
      strings.HasSuffix(entry.Name(), ".ly") {
      files[entry.Name()] = true
    }
  }
  return files, nil
}

func readPieces(catalog string) (map[string]*Piece, error) {
  files, err := listCatalogFiles(catalog)
  if err != nil {
    return nil, err
  }
  lyrics, err := listLyricsFiles()
  if err != nil {
    return nil, err
  }
  ps := map[string]*Piece{}
  for _, file := range files {
    pieces, err := readCatalogFile(file)
    if err != nil {
      return nil, err
    }
    for _, piece := range pieces {
      piece.addMeta()
      checkErr := piece.check()
      if checkErr != nil {
        return nil, err
      }
      if piece.Lyr != "" && piece.Lyr != "none" {
        lyrFile := piece.Lyr + ".ly"
        if !lyrics[lyrFile] {
          return nil, fmt.Errorf("%s: missing lyrics file", piece.ID)
        }
        // Override automatic Lyrics with lyr: Lyrics2
        piece.LyricsFile = lyrFile
      }
      if piece.Lyr == "none" || !lyrics[piece.LyricsFile] {
        piece.LyricsFile = "" // Piece does not have lyrics
      }
      ps[piece.ID] = piece
    }
  }
  if len(ps) == 0 {
    return nil, errors.New("no pieces to process")
  }
  return ps, nil
}
