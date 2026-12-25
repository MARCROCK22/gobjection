package main

import (
	"slices"
	"strings"
	"testing"
)

func TestSplitThaiWords(t *testing.T) {
	tests := []struct {
		name string
		want []string
	}{
		{"words", []string{"พยาน", "บอก", "ว่า", "เห็น", "จำเลย"}},
		{"a name that starts like a word", []string{"มาร์กาเรต"}},
		{"a name stays with the words around it", []string{"จำเลย", "ชื่อมาร์กาเรต"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := splitThaiWords([]rune(strings.Join(test.want, "")))
			if !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
