package main

import (
	"context"
	"os"

	"github.com/MuhametSmaili/hetki/cmd"
)

func main() {
	if err := cmd.Execute(context.Background()); err != nil {
		os.Exit(1)
	}
}
