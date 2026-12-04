package foggyforest

import (
	"bufio"
	"fmt"
	"os"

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

var FoggyforestCmd = &cobra.Command{
	Use: "foggy-forest",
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
	FoggyforestCmd.Flags().StringVar(&filePath, "input-file", "", "path to file containing inputs")
	if err := FoggyforestCmd.MarkFlagRequired("input-file"); err != nil {
		panic(err)
	}
	FoggyforestCmd.Flags().IntVar(&part, "part", 0, "part (1 or 2)")
	if err := FoggyforestCmd.MarkFlagRequired("part"); err != nil {
		panic(err)
	}
}

func solve(filePath string, part Part) (int, error) {

	var forest_map []string
	var start [2]int
	var total int
	var subtotal int

	file, err := os.Open(filePath)
	if err != nil {
		return -1, err
	}
	defer file.Close()

	sc := bufio.NewScanner(file)

	for sc.Scan() {
		forest_map = append(forest_map, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return -1, err
	}

	for i, line := range forest_map {
		for j, point := range line {
			if point == '#' {
				start[0] = i
				start[1] = j
				for k := start[1] + 1; k < len(line); k++ {
					if line[k] == '#' {
						distance := k - start[1]
						if start[0]+distance < len(forest_map) && start[1]+distance < len(line) {
							if forest_map[start[0]+distance][start[1]] == '#' && forest_map[start[0]+distance][start[1]+distance] == '#' {
								subtotal += 1
							}
						}
					}
				}
			}
		}
	}

	switch part {
	case PART_ONE:
		return subtotal, nil
	case PART_TWO:
		for i, line := range forest_map {
			for j, point := range line {
				if point == '#' {
					start[0] = i
					start[1] = j
					for k := start[0]; k < len(forest_map); k++ {
						for l := start[1]; l < len(line); l++ {
							if forest_map[k][l] == '#' && (k != start[0] || l != start[1]) {
								distance_x := k - start[0]
								distance_y := l - start[1]
								if start[0]+distance_y < len(forest_map) && start[1]-distance_x >= 0 && start[0]+distance_y+distance_x < len(forest_map) && start[1]-distance_x+distance_y < len(line) && start[1]-distance_x+distance_y >= 0 {
									if forest_map[start[0]+distance_y][start[1]-distance_x] == '#' && forest_map[start[0]+distance_y+distance_x][start[1]-distance_x+distance_y] == '#' {
										total += 1
									}
								}
							}
						}
					}
				}
			}
		}
		return total - subtotal, nil
	}
	return 0, nil
}
