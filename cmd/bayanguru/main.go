package main

import (
	"context"
	"fmt"
	"os"

	"github.com/volodymyrprokopyuk/bayanguru"
)

func main() {
  err := bayanguru.BayanguruCmd().Run(context.Background(), os.Args)
  if err != nil {
    fmt.Fprintf(os.Stderr, "%s\n", bayanguru.Red("%s", err))
    os.Exit(1)
  }
}
