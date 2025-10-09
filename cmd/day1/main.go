package main

import (
	_ "embed"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	// fmt.Println(partOne())
	fmt.Println(partTwo())
}

func partOne() (int, error) {
	lines := strings.Split(input, "\n")
	var left []string
	var right []string
	for _, line := range lines {
		pair := strings.Split(line, "   ")
		left = append(left, pair[0])
		right = append(right, pair[1])
	}

	sort.Strings(left)
	sort.Strings(right)

	sum := 0.0
	for i := range len(left) {
		l, err := strconv.Atoi(left[i])
		if err != nil {
			return 0, errors.New("conversion error")
		}
		r, err := strconv.Atoi(right[i])
		if err != nil {
			return 0, errors.New("conversion error")
		}
		sum += math.Abs(float64(l) - float64(r))
	}

	return int(sum), nil
}

func partTwo() (int, error) {
	lines := strings.Split(input, "\n")
	var left []string
	var right []string
	for _, line := range lines {
		pair := strings.Split(line, "   ")
		left = append(left, pair[0])
		right = append(right, pair[1])
	}

	sort.Strings(left)
	sort.Strings(right)

	leftCount := make(map[int]int)
	rightCount := make(map[int]int)

	for i := range len(left) {
		l, err := strconv.Atoi(left[i])
		if err != nil {
			return 0, errors.New("conversion error")
		}
		r, err := strconv.Atoi(right[i])
		if err != nil {
			return 0, errors.New("conversion error")
		}

		leftCount[l] += 1
		rightCount[r] += 1
	}

	sum := 0
	for number, count := range leftCount {
		if _, ok := rightCount[number]; !ok {
			continue
		}
		sum += number * count * rightCount[number]
	}

	return sum, nil
}
