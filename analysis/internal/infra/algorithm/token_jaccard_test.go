package algorithm

import (
	"fmt"
	"strings"
	"testing"
)

func TestJaccardCompare(t *testing.T) {
	algo := NewJaccardAlgorithm()

	tests := []struct {
		name string
		t1   string
		t2   string
		want float64
	}{
		{"Identical", "hello world", "hello world", 1.0},
		{"Different", "hello world", "foo bar", 0.0},
		{"Partial", "hello world", "hello", 0.5},
		{"Empty1", "", "hello", 0.0},
		{"Empty2", "hello", "", 0.0},
		{"BothEmpty", "", "", 1.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := algo.Compare(tt.t1, tt.t2)
			if got != tt.want {
				t.Errorf("Compare() = %v, want %v", got, tt.want)
			}
		})
	}
}

func BenchmarkJaccardCompare(b *testing.B) {
	// Create a large text with many UNIQUE tokens to force map growth.
	// We want ~4000 unique tokens.
	var sb strings.Builder
	for i := 0; i < 4000; i++ {
		sb.WriteString(fmt.Sprintf("token%d ", i))
	}
	text1 := sb.String()

	// text2 is identical to text1 to ensure worst-case intersection logic (looking up all tokens)
	// or similar enough.
	text2 := text1

	algo := NewJaccardAlgorithm()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		algo.Compare(text1, text2)
	}
}
