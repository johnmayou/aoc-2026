package main

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRun(t *testing.T) {
	days := map[int]solver{
		1: func(input []byte) (int, int, error) { return len(input), 12, nil },
		2: func([]byte) (int, int, error) { return 21, -22, nil },
		3: func([]byte) (int, int, error) { return 0, 0, errors.New("bad input") },
		4: func([]byte) (int, int, error) { return 41, 42, nil },
	}
	inputs := fstest.MapFS{
		"day01/input.txt": {Data: []byte("eleven char")},
		"day02/input.txt": {Data: []byte("x")},
		"day03/input.txt": {Data: []byte("x")},
	}

	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr string
	}{
		{name: "runs day 1", args: []string{"-day", "1"}, want: "Part 1: 11\nPart 2: 12\n"},
		{name: "runs day 2 with equals form", args: []string{"-day=2"}, want: "Part 1: 21\nPart 2: -22\n"},
		{name: "missing flag defaults to day 0", args: nil, wantErr: "invalid day: 0"},
		{name: "unknown day", args: []string{"-day", "13"}, wantErr: "invalid day: 13"},
		{name: "negative day", args: []string{"-day", "-1"}, wantErr: "invalid day: -1"},
		{name: "non-numeric day", args: []string{"-day", "one"}, wantErr: "invalid value"},
		{name: "unknown flag", args: []string{"-year", "2026"}, wantErr: "flag provided but not defined"},
		{name: "solver error", args: []string{"-day", "3"}, wantErr: "day 3: bad input"},
		{name: "missing input file", args: []string{"-day", "4"}, wantErr: "day04/input.txt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := run(tt.args, &out, inputs, days)

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				if out.Len() != 0 {
					t.Errorf("output = %q, want none", out.String())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMappingCoversAllDays(t *testing.T) {
	for day := 1; day <= 12; day++ {
		if mapping[day] == nil {
			t.Errorf("day %d not registered", day)
		}
	}
}
