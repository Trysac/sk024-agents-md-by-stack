package main

import (
	"os"

	"github.com/Trysac/sk024-agents-md-by-stack"
)

func main() {
	os.Exit(agentsmdbystack.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
