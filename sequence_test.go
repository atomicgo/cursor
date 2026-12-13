package cursor

import (
	"math"
	"strconv"
	"testing"
)

func TestSequenceFunctions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		f    func(int) string
		n    int
		want string
	}{
		{"UpSequence", UpSequence, 3, "\x1b[3A"},
		{"UpSequence", UpSequence, 0, ""},
		{"UpSequence", UpSequence, -1, ""},
		{"DownSequence", DownSequence, 12, "\x1b[12B"},
		{"DownSequence", DownSequence, 0, ""},
		{"RightSequence", RightSequence, 1, "\x1b[1C"},
		{"RightSequence", RightSequence, -5, ""},
		{"LeftSequence", LeftSequence, 2, "\x1b[2D"},
		{"LeftSequence", LeftSequence, 0, ""},
		{"HorizontalAbsoluteSequence", HorizontalAbsoluteSequence, 0, "\x1b[1G"},
		{"HorizontalAbsoluteSequence", HorizontalAbsoluteSequence, 9, "\x1b[10G"},
		{"HorizontalAbsoluteSequence", HorizontalAbsoluteSequence, -3, "\x1b[1G"},
		{"HorizontalAbsoluteSequence", HorizontalAbsoluteSequence, math.MaxInt, "\x1b[" + strconv.Itoa(math.MaxInt) + "G"},
		{"HorizontalAbsoluteSequence", HorizontalAbsoluteSequence, math.MinInt, "\x1b[1G"},
		{"UpSequence", UpSequence, math.MaxInt, "\x1b[" + strconv.Itoa(math.MaxInt) + "A"},
	}

	for _, tt := range tests {
		if got := tt.f(tt.n); got != tt.want {
			t.Errorf("%s(%d) = %q; want %q", tt.name, tt.n, got, tt.want)
		}
	}
}

func TestSequenceConstants(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ got, want string }{
		"HideSequence":            {HideSequence, "\x1b[?25l"},
		"ShowSequence":            {ShowSequence, "\x1b[?25h"},
		"ClearLineSequence":       {ClearLineSequence, "\x1b[2K"},
		"ClearSequence":           {ClearSequence, "\x1b[K"},
		"ClearScreenDownSequence": {ClearScreenDownSequence, "\x1b[J"},
		"BeginSyncSequence":       {BeginSyncSequence, "\x1b[?2026h"},
		"EndSyncSequence":         {EndSyncSequence, "\x1b[?2026l"},
		"SaveSequence":            {SaveSequence, "\x1b7"},
		"RestoreSequence":         {RestoreSequence, "\x1b8"},
		"RequestPositionSequence": {RequestPositionSequence, "\x1b[?6n"},
	}

	for name, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q; want %q", name, tt.got, tt.want)
		}
	}
}

func TestPositionSequence(t *testing.T) {
	t.Parallel()

	maxInt := strconv.Itoa(math.MaxInt)

	tests := []struct {
		row, column int
		want        string
	}{
		{0, 0, "\x1b[1;1H"},
		{4, 9, "\x1b[5;10H"},
		{-1, -7, "\x1b[1;1H"},
		{math.MaxInt, math.MaxInt, "\x1b[" + maxInt + ";" + maxInt + "H"},
	}

	for _, tt := range tests {
		if got := PositionSequence(tt.row, tt.column); got != tt.want {
			t.Errorf("PositionSequence(%d, %d) = %q; want %q", tt.row, tt.column, got, tt.want)
		}
	}
}
