package dustyshed

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

type Part int

const (
	PART_ONE Part = 1
	PART_TWO Part = 2
	MAX_INT       = 2147483647
)

var filePath string
var part int

var DustyshedCmd = &cobra.Command{
	Use: "dusty-shed",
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
	DustyshedCmd.Flags().StringVar(&filePath, "input-file", "", "path to file containing inputs")
	if err := DustyshedCmd.MarkFlagRequired("input-file"); err != nil {
		panic(err)
	}
	DustyshedCmd.Flags().IntVar(&part, "part", 0, "part (1 or 2)")
	if err := DustyshedCmd.MarkFlagRequired("part"); err != nil {
		panic(err)
	}
}

func solve(filePath string, part Part) (int, error) {
	var countByID = make(map[int]int)

	file, err := os.Open(filePath)
	if err != nil {
		return -1, err
	}
	defer file.Close()

	sc := bufio.NewScanner(file)

	for sc.Scan() {
		val, err := strconv.Atoi(sc.Text())
		if err != nil {
			return -1, err
		}
		if _, ok := countByID[val]; !ok {
			countByID[val] = 1
		} else {
			countByID[val] += 1
		}
	}
	if err := sc.Err(); err != nil {
		return -1, err
	}
	var out [3]int
	for i := range 3 {
		switch part {
		case PART_ONE:
			max := 0
			maxID := 0
			for k, v := range countByID {
				if v > max {
					max = v
					maxID = k
				}
			}
			out[i] = maxID
			countByID[maxID] = 0
		case PART_TWO:
			min := MAX_INT
			minID := 0
			for k, v := range countByID {
				if v < min {
					min = v
					minID = k
				}
			}
			out[i] = minID
			countByID[minID] = MAX_INT
		}
	}

	return out[0] * out[1] * out[2], nil
}
