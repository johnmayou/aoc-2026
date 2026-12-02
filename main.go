package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"

	"aoc-2026/day01"
	"aoc-2026/day02"
	"aoc-2026/day03"
	"aoc-2026/day04"
	"aoc-2026/day05"
	"aoc-2026/day06"
	"aoc-2026/day07"
	"aoc-2026/day08"
	"aoc-2026/day09"
	"aoc-2026/day10"
	"aoc-2026/day11"
	"aoc-2026/day12"
)

type solver func(input []byte) (part1, part2 int, err error)

var mapping = map[int]solver{
	1:  day01.Solve,
	2:  day02.Solve,
	3:  day03.Solve,
	4:  day04.Solve,
	5:  day05.Solve,
	6:  day06.Solve,
	7:  day07.Solve,
	8:  day08.Solve,
	9:  day09.Solve,
	10: day10.Solve,
	11: day11.Solve,
	12: day12.Solve,
}

func run(args []string, out io.Writer, inputs fs.FS, days map[int]solver) error {
	flags := flag.NewFlagSet("aoc", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	day := flags.Int("day", 0, "The day number to run")
	if err := flags.Parse(args); err != nil {
		return err
	}

	solve, ok := days[*day]
	if !ok {
		return fmt.Errorf("invalid day: %d", *day)
	}

	input, err := fs.ReadFile(inputs, fmt.Sprintf("day%02d/input.txt", *day))
	if err != nil {
		return err
	}

	if input[len(input)-1] == '\n' {
		input = input[:len(input)-1]
	}

	part1, part2, err := solve(input)
	if err != nil {
		return fmt.Errorf("day %d: %w", *day, err)
	}
	fmt.Fprintf(out, "Part 1: %d\n", part1)
	fmt.Fprintf(out, "Part 2: %d\n", part2)
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.DirFS("."), mapping); err != nil {
		log.Fatal(err)
	}
}
