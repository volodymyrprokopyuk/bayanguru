package bayanguru

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"text/template"

	pdf "github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/volodymyrprokopyuk/bayanguru/cli/catalog"
)

type engraveCommand struct {
  catalog string
  engraveBook bool
  initPiece bool
  initLyrics bool
  includeMeta bool
  excludeLyrics bool
  lint bool
  optimize bool
  ids []string
  // lyrics map[string]bool
}

func copyFile(src, dst string) (int64, error) {
  srcFile, err := os.Open(src) //nolint:gosec,gocritic
  if err != nil {
    return 0, err
  }
  defer func() {
    _ = srcFile.Close()
  }()
  dstFile, err := os.Create(dst) //nolint:gosec,gocritic
  if err != nil {
    return 0, err
  }
  defer func() {
    _ = dstFile.Close()
  }()
  return io.Copy(dstFile, srcFile)
}

func initPiece(piece *Piece) error {
  pieceFile := filepath.Join(SourceDir, piece.Src, piece.File + ".ly")
  _, err := os.Stat(pieceFile)
  if err == nil {
    return fmt.Errorf("%s already exists", pieceFile)
  }
  pieceDir := filepath.Join(SourceDir, piece.Src)
  err = os.MkdirAll(pieceDir, 0o755) //nolint:gosec,gocritic
  if err != nil {
    return err
  }
  var initFile string
  switch piece.Ens {
  case "sol":
    initFile = "initSol.ly"
  case "duo":
    initFile = "initDuo.ly"
  case "vc1":
    initFile = "initVc1.ly"
  case "vc2":
    initFile = "initVc2.ly"
  }
  initFile = filepath.Join(SourceDir, "template", initFile)
  _, err = copyFile(initFile, pieceFile)
  if err != nil {
    return err
  }
  fmt.Printf(
    "%s %s\n", catalog.BlueTit("init"), catalog.BlueSub("%s", pieceFile),
  )
  return nil
}

func initLyrics(piece *Piece) error {
  lyrFile := filepath.Join(SourceDir, "lyrics", lyricsFile(piece.Tit))
  _, err := os.Stat(lyrFile)
  if err == nil {
    return fmt.Errorf("%s already exists", lyrFile)
  }
  initFile := filepath.Join(SourceDir, "template", "initLyr.ly")
  _, err = copyFile(initFile, lyrFile)
  if err != nil {
    return err
  }
  fmt.Printf(
    "%s %s\n", catalog.BlueTit("init"), catalog.BlueSub("%s", lyrFile),
  )
  return nil
}

func withArgs(args ...string) map[string]string {
  keys := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
  l := min(len(args), len(keys))
  argMap := make(map[string]string, l)
  for i := range l {
    argMap[keys[i]] = args[i]
  }
  return argMap
}

func splitArgs(str string) map[string]string {
  return withArgs(strings.SplitN(str, " ; ", 8)...)
}

func strJoin(sep string, slc []string) string {
  return strings.Join(slc, sep)
}

func makeTemplate(targetFile string) (*template.Template, error) {
  tpl := template.New("score")
  tpl.Funcs(template.FuncMap{
    "w": withArgs,
    "split": splitArgs,
    "join": strJoin,
  })
  scoreFile := filepath.Join(SourceDir, "template", "score.ly")
  targetFile = filepath.Join(SourceDir, "template", targetFile)
  return tpl.ParseFiles(scoreFile, targetFile)
}

func templatePool(targetFile string) (*sync.Pool, error) {
  _, err := makeTemplate(targetFile) // Validate Lilypond templates
  if err != nil {
    return nil, err
  }
  var tplPool = sync.Pool{
    New: func() any {
      tpl, _ := makeTemplate(targetFile)
      return tpl
    },
  }
  return &tplPool, nil
}

func engraveScore(w io.Writer, score, scoreFile string) error {
  scorePDF := filepath.Join(PieceDir, scoreFile)
  _, _ = fmt.Fprintf(
    w, "%s %s\n",
    catalog.BlueTit("engrave"), catalog.BlueSub("%s.pdf", scorePDF),
  )
  lyCmd := exec.Command( //nolint:gosec,gocritic
    "lilypond", "-d", "backend=cairo", "-l", "WARN", "-f", "pdf", "-o", scorePDF, "-",
  )
  lyCmd.Stdin = strings.NewReader(score)
  lyCmd.Stdout = w
  lyCmd.Stderr = w
  return lyCmd.Run()
}

var pdfCfg = model.NewDefaultConfiguration()

func optimizeScore(w io.Writer, scoreFile string) error {
  scorePDF := filepath.Join(PieceDir, scoreFile + ".pdf")
  _, _ = fmt.Fprintf(
    w, "%s %s\n", catalog.BlueTit("optimize"), catalog.BlueSub("%s", scorePDF),
  )
  return pdf.OptimizeFile(context.Background(), scorePDF, scorePDF, pdfCfg, nil)
}

func templateLyrics(
  tpl *template.Template, piece *Piece, ec *engraveCommand,
) error {
  if piece.LyricsFile != "" && tpl.Lookup(piece.LyricsFile) == nil {
    lyricsFile := filepath.Join(SourceDir, "lyrics", piece.LyricsFile)
    _, err := tpl.ParseFiles(lyricsFile)
    if err != nil {
      return err
    }
  }
  return nil
}

func templatePiece(
  tpl *template.Template, piece *Piece, ec *engraveCommand,
) error {
  piece.Meta = ec.includeMeta
  pieceFile := filepath.Join(SourceDir, piece.Src, piece.File + ".ly")
  _, err := tpl.ParseFiles(pieceFile)
  if err != nil {
    return err
  }
  if !ec.excludeLyrics {
    err = templateLyrics(tpl, piece, ec)
    if err != nil {
      return err
    }
  }
  var w strings.Builder
  switch piece.Ens {
  case "sol":
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "rightHand", piece)
    if err != nil {
      return err
    }
    piece.RightHand = w.String()
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "leftHand", piece)
    if err != nil {
      return err
    }
    piece.LeftHand = stradella(w.String())
    if !ec.excludeLyrics && piece.LyricsFile != "" {
      w.Reset()
      err = tpl.ExecuteTemplate(&w, piece.LyricsFile, piece)
      if err != nil {
        return err
      }
      piece.Lyrics = w.String()
    }
  case "duo":
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "rightHandOne", piece)
    if err != nil {
      return err
    }
    piece.RightHandOne = w.String()
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "leftHandOne", piece)
    if err != nil {
      return err
    }
    piece.LeftHandOne = stradella(w.String())
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "rightHandTwo", piece)
    if err != nil {
      return err
    }
    piece.RightHandTwo = w.String()
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "leftHandTwo", piece)
    if err != nil {
      return err
    }
    piece.LeftHandTwo = stradella(w.String())
  case "vc1":
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "vocal", piece)
    if err != nil {
      return err
    }
    piece.Vocal = w.String()
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "rightHand", piece)
    if err != nil {
      return err
    }
    piece.RightHand = w.String()
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "leftHand", piece)
    if err != nil {
      return err
    }
    piece.LeftHand = stradella(w.String())
    if !ec.excludeLyrics && piece.LyricsFile != "" {
      w.Reset()
      err = tpl.ExecuteTemplate(&w, piece.LyricsFile, piece)
      if err != nil {
        return err
      }
      piece.Lyrics = w.String()
    }
  case "vc2":
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "vocalOne", piece)
    if err != nil {
      return err
    }
    piece.VocalOne = w.String()
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "vocalTwo", piece)
    if err != nil {
      return err
    }
    piece.VocalTwo = w.String()
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "rightHand", piece)
    if err != nil {
      return err
    }
    piece.RightHand = w.String()
    w.Reset()
    err = tpl.ExecuteTemplate(&w, "leftHand", piece)
    if err != nil {
      return err
    }
    piece.LeftHand = stradella(w.String())
    if ec.excludeLyrics && piece.LyricsFile != "" {
      w.Reset()
      err = tpl.ExecuteTemplate(&w, piece.LyricsFile, piece)
      if err != nil {
        return err
      }
      piece.Lyrics = w.String()
    }
  }
  return nil
}

func engravePiece(
  w io.Writer, tplPool *sync.Pool, piece *Piece, ec *engraveCommand,
) error {
  piece.print(w)
  if ec.lint {
    err := lintPiece(w, piece)
    if err != nil {
      return err
    }
  }
  tpl := tplPool.Get().(*template.Template) //nolint:errcheck,gocritic
  defer tplPool.Put(tpl)
  err := templatePiece(tpl, piece, ec)
  if err != nil {
    return err
  }
  var pieceScore strings.Builder
  err = tpl.ExecuteTemplate(&pieceScore, "score.ly", piece)
  if err != nil {
    return err
  }
  err = engraveScore(w, pieceScore.String(), piece.File)
  if err != nil {
    return err
  }
  if ec.optimize {
    err := optimizeScore(w, piece.File)
    if err != nil {
      return err
    }
  }
  return nil
}

func fanOutEngravePieces(
  ctx context.Context, wg *sync.WaitGroup,
  chPieces <-chan *Piece, chErrors chan<- error,
  tplPool *sync.Pool, ec *engraveCommand,
) {
  defer wg.Done()
  var w strings.Builder
  for {
    select {
    case <- ctx.Done():
      return
    case piece, open := <- chPieces:
      if !open {
        return
      }
      w.Reset()
      err := engravePiece(&w, tplPool, piece, ec)
      fmt.Print(w.String())
      if err != nil {
        chErrors <- err
        return
      }
    }
  }
}

func engravePieces(pieces []*Piece, ec *engraveCommand) error {
  tplPool, err := templatePool("piece.ly")
  if err != nil {
    return err
  }
  n := min(len(pieces), runtime.GOMAXPROCS(0))
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()
  chPieces, chErrors := make(chan *Piece), make(chan error, n)
  var ewg sync.WaitGroup
  ewg.Add(1)
  go func() {
    defer ewg.Done()
    err = <- chErrors
    if err != nil {
      cancel()
    }
  }()
  var wg sync.WaitGroup
  for range n {
    wg.Add(1)
    go fanOutEngravePieces(ctx, &wg, chPieces, chErrors, tplPool, ec)
  }
  pieces: for _, piece := range pieces {
    select {
    case <- ctx.Done():
      break pieces
    case chPieces <- piece:
    }
  }
  close(chPieces)
  wg.Wait()
  close(chErrors)
  ewg.Wait()
  return err
}

func engrave (ec *engraveCommand) error {
  // Pieces read
  pieces, err := readPieces(ec.catalog)
  if err != nil {
    return err
  }
  // Piece initialize
  if ec.initPiece {
    piece, exist := pieces[ec.ids[0]]
    if !exist {
      return fmt.Errorf("%s: piece not found", ec.ids[0])
    }
    return initPiece(piece)
  }
  // Piece lyrics initialize
  if ec.initLyrics {
    piece, exist := pieces[ec.ids[0]]
    if !exist {
      return fmt.Errorf("%s: piece not found", ec.ids[0])
    }
    return initLyrics(piece)
  }
  // Books engrave
  // if ec.engraveBook {
  //   return engraveBooks(books, ec)
  // }
  // Pieces filter
  ps := []*Piece{}
  for _, id := range ec.ids {
    piece, exists := pieces[id]
    if !exists {
      return fmt.Errorf("%s: not in catalog", id)
    }
    ps = append(ps, piece)
  }
  // Pieces engrave
  return engravePieces(ps, ec)
}
