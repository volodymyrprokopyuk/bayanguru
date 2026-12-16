package main

import (
	"context"
	"fmt"
	"os"

	"github.com/volodymyrprokopyuk/bayanguru"
	"github.com/volodymyrprokopyuk/bayanguru/cli/catalog"
)

func main() {
  err := bayanguru.BayanguruCmd().Run(context.Background(), os.Args)
  if err != nil {
    fmt.Fprintf(os.Stderr, "%s\n", catalog.RedTit("%s", err))
    os.Exit(1)
  }
}
