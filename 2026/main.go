package main

import (
	dustyshed "adventofcode/dusty-shed"
	foggyforest "adventofcode/foggy-forest"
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
	rootCmd.AddCommand(foggyforest.FoggyforestCmd)
	err := rootCmd.Execute()
	if err != nil {
		log.Fatalf("%v", err)
	}
}
