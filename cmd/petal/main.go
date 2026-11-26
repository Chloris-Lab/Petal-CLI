package main

import (
	"fmt"
	"os"

	"github.com/Chloris-Lab/Petal-CLI/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
