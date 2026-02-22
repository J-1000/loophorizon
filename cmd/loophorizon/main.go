package main

import (
	"os"

	"github.com/J-1000/loophorizon/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
