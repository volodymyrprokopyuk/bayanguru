package bayanguru

import (
	"context"
	"errors"

	"github.com/urfave/cli/v3"
)

var queries = map[string]string{
  "tit": "piece title",
  "com": "piece composer",
  "arr": "piece arranger",
  "art": "arrangement type",
  "aut": "lyrics author",
  "lcs": "piece license",
  "org": "piece origin",
  "sty": "piece style",
  "gnr": "piece genre",
  "ton": "piece tonality",
  "frm": "piece form",
  "bss": "piece bass",
  "lvl": "piece level",
  "ens": "piece ensemble",
}

func cmdQueries(cmd *cli.Command) (map[string]string, error) {
  qs := map[string]string{}
  for name := range queries {
    query := cmd.String(name)
    if query != "" {
      qs[name] = query
    }
  }
  return qs, nil
}

func engraveAction(ctx context.Context, cmd *cli.Command) error {
  // Options read
  catalog := cmd.String("catalog")
  engraveBook := cmd.Bool("book")
  initPiece := cmd.Bool("init")
  initLyrics := cmd.Bool("init-lyrics")
  includeMeta := cmd.Bool("include-meta")
  excludeLyrics := cmd.Bool("exclude-lyrics")
  lint := cmd.Bool("lint")
  optimize := cmd.Bool("optimize")
  ids := cmd.Args().Slice()
  // Command check
  if initPiece && len(ids) != 1 {
    return errors.New("single id is required")
  }
  if initLyrics && len(ids) != 1 {
    return errors.New("single id is required")
  }
  // Command create
  ec := &engraveCommand{
    catalog: catalog,
    engraveBook: engraveBook,
    initPiece: initPiece,
    initLyrics: initLyrics,
    includeMeta: includeMeta,
    excludeLyrics: excludeLyrics,
    lint: lint,
    optimize: optimize,
    ids: ids,
  }
  // Engrave pieces or books
  return engrave(ec)
}

func engraveCmd() *cli.Command {
  cmd := &cli.Command{
    Name: "engrave",
    Usage: "Engrave pieces and books",
    Description:
`Engrave command initializes, lints, engraves, and optimizes pieces and books`,
    ArgsUsage:
`
   bayanguru engrave [-c catalog] pieces... [--init] [--init-lyrics]
   bayanguru engrave [-c catalog] --book books...
   bayanguru engrave --include-meta --exclude-lyrics --lint --optimize`,
    Action: engraveAction,
  }
  cmd.Flags = []cli.Flag{
    &cli.StringFlag{
      Name: "catalog",
      Usage: "read catalog files",
      Aliases: []string{"c"},
    },
    &cli.BoolFlag{
      Name: "book",
      Usage: "engrave books",
      Aliases: []string{"b"},
    },
    &cli.BoolFlag{
      Name: "init",
      Usage: "initialize a new piece from template",
      Aliases: []string{"i"},
    },
    &cli.BoolFlag{
      Name: "init-lyrics",
      Usage: "initialize lyrics for a piece",
    },
    &cli.BoolFlag{
      Name: "include-meta",
      Usage: "include piece meta information below title",
    },
    &cli.BoolFlag{
      Name: "exclude-lyrics",
      Usage: "exclude lyrics after piece score",
    },
    &cli.BoolFlag{
      Name: "lint",
      Usage: "lint piece source code before engraving",
      Aliases: []string{"l"},
    },
    &cli.BoolFlag{
      Name: "optimize",
      Usage: "optimize piece PDF after engraving",
      Aliases: []string{"o"},
    },
  }
  return cmd
}

func BayanguruCmd() *cli.Command{
  cmd := &cli.Command{
    Name: "bayanguru",
    Usage: "Engrave, play, and publish sheet music for bayan",
    Description:
`Bayanguru engraves pieces and books of sheet music for bayan. Bayanguru
selectively plays pieces from the catalog using a classification and search
system based on catalog metadata. Bayanguru publishes high quality PDF pieces,
lyrics, and books on the web`,
    ArgsUsage: `
   bayanguru engrave | play | publish pieces... | books... [options]`,
    Version: "rolling release",
    UseShortOptionHandling: true,
    Commands: []*cli.Command{
      engraveCmd(), // playCmd(), publishCmd(),
    },
  }
  return cmd
}
