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
)

type engraveOpt struct {
  catalog string
  engraveBook bool
  initPiece bool
  initLyrics bool
  includeMeta bool
  excludeLyrics bool
  lint bool
  optimize bool
  ids []string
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
  pieceDir := filepath.Join(SourceDir, piece.Src)
  pieceFile := filepath.Join(pieceDir, piece.File + ".ly")
  _, err := os.Stat(pieceFile)
  if err == nil {
    return fmt.Errorf("%s: %s already exists", piece.ID, pieceFile)
  }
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
  initFile = filepath.Join(TemplateDir, initFile)
  _, err = copyFile(initFile, pieceFile)
  if err != nil {
    return err
  }
  fmt.Printf("%s %s\n", Blue("init"), BlueLight("%s", pieceFile))
  return nil
}

func initLyrics(piece *Piece) error {
  lyrFile := filepath.Join(LyricsDir, lyricsFile(piece.Tit))
  _, err := os.Stat(lyrFile)
  if err == nil {
    return fmt.Errorf("%s: %s already exists", piece.ID, lyrFile)
  }
  initFile := filepath.Join(TemplateDir, "initLyr.ly")
  _, err = copyFile(initFile, lyrFile)
  if err != nil {
    return err
  }
  fmt.Printf("%s %s\n", Blue("init"), BlueLight("%s", lyrFile))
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
    w, "%s %s\n", Blue("engrave"), BlueLight("%s.pdf", scorePDF))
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
    w, "%s %s\n", Blue("optimize"), BlueLight("%s", scorePDF),
  )
  return pdf.OptimizeFile(context.Background(), scorePDF, scorePDF, pdfCfg, nil)
}

func templateLyrics(
  tpl *template.Template, piece *Piece,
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
  tpl *template.Template, piece *Piece, opt *engraveOpt,
) error {
  piece.Meta = opt.includeMeta
  pieceFile := filepath.Join(SourceDir, piece.Src, piece.File + ".ly")
  _, err := tpl.ParseFiles(pieceFile)
  if err != nil {
    return err
  }
  if !opt.excludeLyrics {
    err = templateLyrics(tpl, piece)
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
    if !opt.excludeLyrics && piece.LyricsFile != "" {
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
    if !opt.excludeLyrics && piece.LyricsFile != "" {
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
    if opt.excludeLyrics && piece.LyricsFile != "" {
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
  w io.Writer, tplPool *sync.Pool, piece *Piece, opt *engraveOpt,
) error {
  piece.print(w)
  if opt.lint {
    err := lintPiece(w, piece)
    if err != nil {
      return err
    }
  }
  tpl := tplPool.Get().(*template.Template) //nolint:errcheck,gocritic
  defer tplPool.Put(tpl)
  err := templatePiece(tpl, piece, opt)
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
  if opt.optimize {
    err := optimizeScore(w, piece.File)
    if err != nil {
      return err
    }
  }
  return nil
}

func pieceEngraver(
  ctx context.Context, wg *sync.WaitGroup,
  chPieces <-chan *Piece, chErrors chan<- error,
  tplPool *sync.Pool, opt *engraveOpt,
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
      err := engravePiece(&w, tplPool, piece, opt)
      fmt.Print(w.String())
      if err != nil {
        chErrors <- err
        return
      }
    }
  }
}

func engravePieces(pieces []*Piece, opt *engraveOpt) error {
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()
  n := min(len(pieces), runtime.GOMAXPROCS(0))
  pieceCh, errorCh := make(chan *Piece), make(chan error, n)
  // Error goroutine create
  var err error
  var errorWG sync.WaitGroup
  errorWG.Go(func() {
    err = <- errorCh
    // Cancel context on the first error
    if err != nil {
      cancel()
    }
  })
  // Piece template pool create
  tplPool, err := templatePool("piece.ly")
  if err != nil {
    return err
  }
  // Piece engravers start
  var pieceWG sync.WaitGroup
  for range n {
    pieceWG.Add(1)
    go pieceEngraver(ctx, &pieceWG, pieceCh, errorCh, tplPool, opt)
  }
  // Piece engrave fan out
  pieces: for _, piece := range pieces {
    select {
    case <- ctx.Done():
      break pieces
    case pieceCh <- piece:
    }
  }
  // Piece channel wait
  close(pieceCh)
  pieceWG.Wait()
  // Error channel wait
  close(errorCh)
  errorWG.Wait()
  return err
}

func engrave (opt *engraveOpt) error {
  // Pieces read
  pieceMap, err := readPieces(opt.catalog)
  if err != nil {
    return err
  }
  // Piece initialize
  if opt.initPiece {
    pieceID := opt.ids[0]
    piece, exist := pieceMap[pieceID]
    if !exist {
      return fmt.Errorf("%s: piece not found", pieceID)
    }
    return initPiece(piece)
  }
  // Piece lyrics initialize
  if opt.initLyrics {
    pieceID := opt.ids[0]
    piece, exist := pieceMap[pieceID]
    if !exist {
      return fmt.Errorf("%s: piece not found", pieceID)
    }
    return initLyrics(piece)
  }
  // Books engrave
  // if opt.engraveBook {
  //   return engraveBooks(books, opt)
  // }
  // Pieces filter by ID
  var pieces []*Piece
  if len(opt.ids) == 0 {
    for _, piece := range pieceMap {
      pieces = append(pieces, piece)
    }
  } else {
    for _, pieceID := range opt.ids {
      piece, exist := pieceMap[pieceID]
      if !exist {
        return fmt.Errorf("%s: piece not found", pieceID)
      }
      pieces = append(pieces, piece)
    }
  }
  // Pieces engrave
  return engravePieces(pieces, opt)
}
