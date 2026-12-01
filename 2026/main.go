package main

import (
	dustyshed "adventofcode/dusty-shed"
	"log"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "adventofcode",
}

func main() {
	rootCmd.AddCommand(dustyshed.DustyshedCmd)
	err := rootCmd.Execute()
	if err != nil {
		log.Fatalf("%v", err)
	}
}
