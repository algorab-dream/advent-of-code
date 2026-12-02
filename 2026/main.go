package main

import (
	dustyshed "adventofcode/dusty-shed"
	fulminatingfarmland "adventofcode/fulminating-farmland"
	"log"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "adventofcode",
}

func main() {
	rootCmd.AddCommand(dustyshed.DustyshedCmd)
	rootCmd.AddCommand(fulminatingfarmland.FulminatingfarmlandCmd)
	err := rootCmd.Execute()
	if err != nil {
		log.Fatalf("%v", err)
	}
}
