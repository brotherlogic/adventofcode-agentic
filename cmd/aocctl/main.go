package main

import (
	"context"
	"os"
)

func main() {
	os.Exit(NewApp().Run(context.Background(), os.Args[1:]))
}
