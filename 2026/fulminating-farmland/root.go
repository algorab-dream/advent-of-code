package fulminatingfarmland

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

type Part int

const (
	PART_ONE Part = 1
	PART_TWO Part = 2
	PATTERN       = "roygbv"
)

var filePath string
var part int

var FulminatingfarmlandCmd = &cobra.Command{
	Use: "fulminating-farmland",
	RunE: func(cmd *cobra.Command, args []string) error {

		out, err := solve(filePath, Part(part))
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	},
}

func init() {
	FulminatingfarmlandCmd.Flags().StringVar(&filePath, "input-file", "", "path to file containing inputs")
	if err := FulminatingfarmlandCmd.MarkFlagRequired("input-file"); err != nil {
		panic(err)
	}
	FulminatingfarmlandCmd.Flags().IntVar(&part, "part", 0, "part (1 or 2)")
	if err := FulminatingfarmlandCmd.MarkFlagRequired("part"); err != nil {
		panic(err)
	}
}

func solve(filePath string, part Part) (int, error) {

	path, err := os.ReadFile(filePath)
	if err != nil {
		return -1, err
	}

	total := 0
	pattern_length := len(PATTERN)

	switch part {
	case PART_ONE:
		for _, c := range path {
			total += 1
			for PATTERN[total%pattern_length] != c {
				total += 1
			}
		}
	case PART_TWO:
		var char_count = make([]int, pattern_length)
		for _, c := range path {
			char_count[(strings.Index(PATTERN, string(c))+(pattern_length-1))%pattern_length] += 1
		}
		total += char_count[pattern_length-1] * pattern_length
		delta := 1
		for i := pattern_length - 2; i >= 0; i-- {
			if char_count[i] > 0 {
				total += pattern_length - delta + pattern_length*(char_count[i]-1)
				delta = 1
			} else {
				delta += 1
			}
		}
	}

	return total, nil
}
