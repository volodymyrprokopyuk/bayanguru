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
  argMap := map[string]string{}
  argLen := min(len(args), len(keys))
  for i := range argLen {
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
  scoreFile := filepath.Join(TemplateDir, "score.ly")
  targetFile = filepath.Join(TemplateDir, targetFile)
  return tpl.ParseFiles(scoreFile, targetFile)
}

func templatePool(targetFile string) (*sync.Pool, error) {
  _, err := makeTemplate(targetFile) // Validate LilyPond templates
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

func engraveScore(w io.Writer, pieceScore, pieceFile string) error {
  piecePDF := filepath.Join(PieceDir, pieceFile)
  _, _ = fmt.Fprintf(
    w, "%s %s\n", Blue("engrave"), BlueLight("%s.pdf", piecePDF))
  lyCmd := exec.Command( //nolint:gosec,gocritic
    "lilypond", "-d", "backend=cairo", "-l", "WARN",
    "-f", "pdf", "-o", piecePDF, "-",
  )
  lyCmd.Stdin = strings.NewReader(pieceScore)
  lyCmd.Stdout = w
  lyCmd.Stderr = w
  return lyCmd.Run()
}

var pdfCfg = model.NewDefaultConfiguration()

func optimizeScore(w io.Writer, pieceFile string) error {
  piecePDF := filepath.Join(PieceDir, pieceFile + ".pdf")
  _, _ = fmt.Fprintf(
    w, "%s %s\n", Blue("optimize"), BlueLight("%s", piecePDF),
  )
  return pdf.OptimizeFile(
    context.Background(), piecePDF, piecePDF, pdfCfg, nil,
  )
}

func templateLyrics(tpl *template.Template, piece *Piece) error {
  if piece.LyricsFile != "" && tpl.Lookup(piece.LyricsFile) == nil {
    lyrFile := filepath.Join(LyricsDir, piece.LyricsFile)
    _, err := tpl.ParseFiles(lyrFile)
    if err != nil {
      return err
    }
  }
  return nil
}

func templatePiece(
  tpl *template.Template, piece *Piece, opt *engraveOpt,
) error {
  // Piece template create
  piece.Meta = opt.includeMeta
  pieceFile := filepath.Join(SourceDir, piece.Src, piece.File + ".ly")
  _, err := tpl.ParseFiles(pieceFile)
  if err != nil {
    return err
  }
  // Lyrics template create
  if !opt.excludeLyrics {
    lyricsErr := templateLyrics(tpl, piece)
    if lyricsErr != nil {
      return lyricsErr
    }
  }
  // Templates execute
  var w strings.Builder
  switch piece.Ens {
  case "sol":
    rhErr := tpl.ExecuteTemplate(&w, "rightHand", piece)
    if rhErr != nil {
      return rhErr
    }
    piece.RightHand = w.String()
    w.Reset()
    lhErr := tpl.ExecuteTemplate(&w, "leftHand", piece)
    if lhErr != nil {
      return lhErr
    }
    piece.LeftHand = stradella(w.String())
    if !opt.excludeLyrics && piece.LyricsFile != "" {
      w.Reset()
      lyrErr := tpl.ExecuteTemplate(&w, piece.LyricsFile, piece)
      if lyrErr != nil {
        return lyrErr
      }
      piece.Lyrics = w.String()
    }
  case "duo":
    rh1Err := tpl.ExecuteTemplate(&w, "rightHandOne", piece)
    if rh1Err != nil {
      return rh1Err
    }
    piece.RightHandOne = w.String()
    w.Reset()
    lh1Err := tpl.ExecuteTemplate(&w, "leftHandOne", piece)
    if lh1Err != nil {
      return lh1Err
    }
    piece.LeftHandOne = stradella(w.String())
    w.Reset()
    rh2Err := tpl.ExecuteTemplate(&w, "rightHandTwo", piece)
    if rh2Err != nil {
      return rh2Err
    }
    piece.RightHandTwo = w.String()
    w.Reset()
    lh2Err := tpl.ExecuteTemplate(&w, "leftHandTwo", piece)
    if lh2Err != nil {
      return lh2Err
    }
    piece.LeftHandTwo = stradella(w.String())
  case "vc1":
    vocErr := tpl.ExecuteTemplate(&w, "vocal", piece)
    if vocErr != nil {
      return vocErr
    }
    piece.Vocal = w.String()
    w.Reset()
    rhErr := tpl.ExecuteTemplate(&w, "rightHand", piece)
    if rhErr != nil {
      return rhErr
    }
    piece.RightHand = w.String()
    w.Reset()
    lhErr := tpl.ExecuteTemplate(&w, "leftHand", piece)
    if lhErr != nil {
      return lhErr
    }
    piece.LeftHand = stradella(w.String())
    if !opt.excludeLyrics && piece.LyricsFile != "" {
      w.Reset()
      lyrErr := tpl.ExecuteTemplate(&w, piece.LyricsFile, piece)
      if lyrErr != nil {
        return lyrErr
      }
      piece.Lyrics = w.String()
    }
  case "vc2":
    voc1Err := tpl.ExecuteTemplate(&w, "vocalOne", piece)
    if voc1Err != nil {
      return voc1Err
    }
    piece.VocalOne = w.String()
    w.Reset()
    voc2Err := tpl.ExecuteTemplate(&w, "vocalTwo", piece)
    if voc2Err != nil {
      return voc2Err
    }
    piece.VocalTwo = w.String()
    w.Reset()
    rhErr := tpl.ExecuteTemplate(&w, "rightHand", piece)
    if rhErr != nil {
      return rhErr
    }
    piece.RightHand = w.String()
    w.Reset()
    lhErr := tpl.ExecuteTemplate(&w, "leftHand", piece)
    if lhErr != nil {
      return lhErr
    }
    piece.LeftHand = stradella(w.String())
    if opt.excludeLyrics && piece.LyricsFile != "" {
      w.Reset()
      lyrErr := tpl.ExecuteTemplate(&w, piece.LyricsFile, piece)
      if lyrErr != nil {
        return lyrErr
      }
      piece.Lyrics = w.String()
    }
  }
  return nil
}

func engravePiece(
  w io.Writer, tplPool *sync.Pool, piece *Piece, opt *engraveOpt,
) error {
  // Piece print
  piece.print(w)
  // Piece lint
  if opt.lint {
    err := lintPiece(w, piece)
    if err != nil {
      return err
    }
  }
  // Templates create
  tpl := tplPool.Get().(*template.Template) //nolint:errcheck,gocritic
  defer tplPool.Put(tpl)
  err := templatePiece(tpl, piece, opt)
  if err != nil {
    return err
  }
  // Templates execute
  var pieceScore strings.Builder
  err = tpl.ExecuteTemplate(&pieceScore, "score.ly", piece)
  if err != nil {
    return err
  }
  // Piece engrave
  err = engraveScore(w, pieceScore.String(), piece.File)
  if err != nil {
    return err
  }
  // Piece optimize
  if opt.optimize {
    err := optimizeScore(w, piece.File)
    if err != nil {
      return err
    }
  }
  return nil
}

func pieceEngraver(
  ctx context.Context, pieceCh <-chan *Piece, errorCh chan<- error,
  tplPool *sync.Pool, opt *engraveOpt,
) {
  var w strings.Builder
  for {
    select {
    case <- ctx.Done():
      return
    case piece, open := <- pieceCh:
      if !open {
        return
      }
      w.Reset()
      err := engravePiece(&w, tplPool, piece, opt)
      fmt.Print(w.String())
      if err != nil {
        errorCh <- err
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
    pieceWG.Go(func() {
      pieceEngraver(ctx, pieceCh, errorCh, tplPool, opt)
    })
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
