package main

import (
	_ "time/tzdata"

	"github.com/marcell-k/journal-tui/cmd"
)

func main() {
	cmd.Execute()
}
