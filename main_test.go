package main

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	days := map[int]func() (int, int){
		1: func() (int, int) { return 11, 12 },
		2: func() (int, int) { return 21, -22 },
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := run(tt.args, &out, days)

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
