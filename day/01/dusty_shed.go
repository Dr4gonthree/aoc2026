package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	fmt.Println("Advent of Code - Day 1: Dusty Shed")

	// Part One

	// Load File
	file, err := os.Open("day/01/input")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	r := bufio.NewReader(file)

	var input []int
	for {
		line, _, err := r.ReadLine()
		if len(line) > 0 {
			in, _ := strconv.ParseInt(string(line), 10, 64)
			input = append(input, int(in))
		}
		if err != nil {
			break
		}
	}

	// Make Map of Counts
	input_map := make(map[int]int)

	for i := 0; i < len(input); i++ {
		input_map[input[i]] += 1
	}

	// Sort keys by count
	var keys []int
	for key := range input_map {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return input_map[keys[i]] < input_map[keys[j]]
	})

	// Answer
	answer := keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]

	fmt.Printf("Answer Part One: %v\n", answer)

	// Part Two

	// Answer
	answer_part_two := keys[0] * keys[1] * keys[2]

	fmt.Printf("Answer Part Two: %v\n", answer_part_two)
}
