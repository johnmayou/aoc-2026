package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

var mapping = map[int]func() (int, int){
	1:  day1,
	2:  day2,
	3:  day3,
	4:  day4,
	5:  day5,
	6:  day6,
	7:  day7,
	8:  day8,
	9:  day9,
	10: day10,
	11: day11,
	12: day12,
}

func run(args []string, out io.Writer, days map[int]func() (int, int)) error {
	fs := flag.NewFlagSet("aoc", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	day := fs.Int("day", 0, "The day number to run")
	if err := fs.Parse(args); err != nil {
		return err
	}

	fn, ok := days[*day]
	if !ok {
		return fmt.Errorf("invalid day: %d", *day)
	}

	part1, part2 := fn()
	fmt.Fprintf(out, "Part 1: %d\n", part1)
	fmt.Fprintf(out, "Part 2: %d\n", part2)
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout, mapping); err != nil {
		log.Fatal(err)
	}
}
