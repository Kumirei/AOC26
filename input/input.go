package input

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Data struct {
	Example string
	Input   string
}

func Day(day int) Data {
	var data Data

	file, err := os.ReadFile(fmt.Sprintf("./data/%02d.input.txt", day))
	if err == nil {
		data.Input = strings.TrimSpace(string(file))
	}

	file, err = os.ReadFile(fmt.Sprintf("./data/%02d.example.txt", day))
	if err == nil {
		data.Example = strings.TrimSpace(string(file))
	}

	return data
}

func IntList(input string) []int {
	var list []int

	lines := strings.Split(input, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		list = append(list, n)
	}

	return list
}

func Chars(input string) []string {
	return strings.Split(input, "")
}
