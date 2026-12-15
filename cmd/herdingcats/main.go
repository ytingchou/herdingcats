package main

import (
	"os"

	"herdingcats/internal/core"
)

func main() { os.Exit(core.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
