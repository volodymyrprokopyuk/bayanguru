package bayanguru

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/urfave/cli/v3"
)

const (
  CatalogDir = "catalog"
  SourceDir = "source"
  SourceFile = "source.yaml"
  LyricsDir = "source/lyrics"
  TemplateDir = "source/template"
  PieceDir = "piece"
  BookDir = "book"
  BookFile = "book.yaml"
  PlayedFile = ".played"
)

func engraveAction(ctx context.Context, cmd *cli.Command) error {
  // Options read
  catalog := cmd.String("catalog")
  engraveBook := cmd.Bool("book")
  initPiece := cmd.Bool("init")
  initLyrics := cmd.Bool("init-lyrics")
  includeMeta := cmd.Bool("include-meta")
  excludeLyrics := cmd.Bool("exclude-lyrics")
  forceEngrave := cmd.Bool("force-engrave")
  lint := cmd.Bool("lint")
  optimize := cmd.Bool("optimize")
  ids := cmd.Args().Slice()
  // Options check
  if initPiece && len(ids) != 1 {
    return errors.New("one piece ID must be specified")
  }
  if initLyrics && len(ids) != 1 {
    return errors.New("one piece ID must be specified")
  }
  // Options create
  opt := &engraveOpt{
    catalog: catalog,
    engraveBook: engraveBook,
    initPiece: initPiece,
    initLyrics: initLyrics,
    includeMeta: includeMeta,
    excludeLyrics: excludeLyrics,
    forceEngrave: forceEngrave,
    lint: lint,
    optimize: optimize,
    ids: ids,
  }
  // Pieces engrave
  return engrave(opt)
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
   bayanguru engrave --include-meta --exclude-lyrics
     --force-engrave --lint --optimize`,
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
      Name: "force-engrave",
      Usage: "force engraving up-to-date piece",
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

var queryMap = map[string]string{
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

func buildQueries(cmd *cli.Command) map[string]string {
  queries := map[string]string{}
  for name := range queryMap {
    query := cmd.String(name)
    if query != "" {
      queries[name] = query
    }
  }
  return queries
}

var reSortKey = regexp.MustCompile(`^(?:tit|com|lvl|rnd)$`)

func playAction(ctx context.Context, cmd *cli.Command) error {
  // Options read
  sort := cmd.String("sort")
  list := cmd.Bool("list")
  ignorePlayed := cmd.Bool("ignore-played")
  // Options create
  opt := &playOpt{
    ids: cmd.Args().Slice(),
    queries: buildQueries(cmd),
    sort: sort,
    list: list,
    ignorePlayed: ignorePlayed,
  }
  // Options check
  if len(opt.ids) > 0 && len(opt.queries) > 0 {
    return errors.New("piece IDs and queries cannot be combined")
  }
  if opt.sort != "" && !reSortKey.MatchString(opt.sort) {
    return fmt.Errorf("invalid sort key %s", opt.sort)
  }
  // Pieces play
  return play(opt)
}

func playCmd() *cli.Command {
  cmd := &cli.Command{
    Name: "play",
    Usage: "Play pieces from catalog",
    Description: "Play command queries, sorts, lists, and plays pieces",
    ArgsUsage:
`
   bayanguru play pieces... [--query...] [--sort tit|com|lvl|rnd] [--list] [--ignore-played]`,
    Action: playAction,
  }
  cmd.Flags = []cli.Flag{
    &cli.StringFlag{
      Name: "sort",
      Usage: "sort by title (tit), composer (com), level (lvl), or randomize (rnd) pieces",
    },
    &cli.BoolFlag{
      Name: "list",
      Usage: "list pieces without playing",
    },
    &cli.BoolFlag{
      Name: "ignore-played",
      Usage: "include already played and stop tracking new played pieces",
    },
  }
  for name, usage := range queryMap {
    flag := &cli.StringFlag{Name: name, Usage: usage}
    cmd.Flags = append(cmd.Flags, flag)
  }
  return cmd
}

func BayanguruCmd() *cli.Command{
  cmd := &cli.Command{
    Name: "bayanguru",
    Usage: "Engrave, play, and publish sheet music for bayan",
    Description:
`Bayanguru engraves pieces and books of sheet music for bayan. Bayanguru
selectively plays pieces from the catalog using the classification and search
system based on catalog metadata. Bayanguru publishes high quality PDF pieces,
lyrics, and books on the web`,
    ArgsUsage: `
   bayanguru engrave | play | publish [options] [pieces...] [books...]`,
    Version: "rolling release",
    UseShortOptionHandling: true,
    Commands: []*cli.Command{
      engraveCmd(), playCmd(), // publishCmd(),
    },
  }
  return cmd
}
