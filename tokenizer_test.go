package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// newTestTokenizer returns one that knows a few pieces, whose numbers are their
// positions.
func newTestTokenizer(t *testing.T, pieces ...[]any) *Tokenizer {
	t.Helper()
	vocab := append([][]any{{"<s>", 0}, {"<pad>", 0}, {"</s>", 0}, {"<unk>", 0}}, pieces...)
	text, err := json.Marshal(map[string]any{"model": map[string]any{"vocab": vocab}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tokenizer.json")
	if err := os.WriteFile(path, text, 0o644); err != nil {
		t.Fatal(err)
	}
	tokenizer, err := loadTokenizer(path)
	if err != nil {
		t.Fatal(err)
	}
	return tokenizer
}

func TestTokenizer(t *testing.T) {
	const word, ab, abc, a, b, c, d, cd, tilde = 4, 5, 6, 7, 8, 9, 10, 11, 12
	tokenizer := newTestTokenizer(t,
		[]any{"▁", -2}, []any{"▁ab", -3}, []any{"▁abc", -4},
		[]any{"a", -5}, []any{"b", -5}, []any{"c", -5}, []any{"d", -9}, []any{"cd", -4}, []any{"～", -6},
	)
	tests := map[string][]int64{
		"":            {},
		"ab":          {ab},
		"abc ab":      {abc, ab},
		"abcd":        {ab, cd}, // -7, better than the -13 of abc+d
		"  ab\n\tab ": {ab, ab},
		"ａｂ":          {ab},
		"ab\u200bab":  {ab, ab},
		"a\x00b":      {ab},
		"～a":          {word, tilde, a},
		"c🦀🦀b":        {word, c, unknownID, b},
	}
	for text, want := range tests {
		want = append(append([]int64{startID}, want...), endID)
		if got := tokenizer.encode(text); !slices.Equal(got, want) {
			t.Errorf("%q is %v, want %v", text, got, want)
		}
	}

	if long := tokenizer.encode(strings.Repeat("ab ", 1_000)); len(long) != maxTokens || long[maxTokens-1] != endID {
		t.Errorf("a long text has %d numbers and ends with %d", len(long), long[len(long)-1])
	}
}
