package main

import (
	"log"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// wordBreak is an invisible space that marks where a line can be cut.
const wordBreak = '\u200b'

var thaiText = regexp.MustCompile(`\p{Thai}+`)

// thaiWords is the set of known words. It is only loaded if there is Thai text.
var thaiWords = sync.OnceValue(func() map[string]bool {
	path := "assets/textbox/thai/words_th.txt"
	data, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("failed to read words from path %s: %v", path, err)
	}
	words := make(map[string]bool)
	for line := range strings.Lines(string(data)) {
		words[strings.TrimSpace(line)] = true
	}
	return words
})

// markThaiWords puts a wordBreak between the words of Thai text, which has no
// spaces there.
func markThaiWords(text string) string {
	return thaiText.ReplaceAllStringFunc(text, func(words string) string {
		return strings.Join(splitThaiWords([]rune(words)), string(wordBreak))
	})
}

// splitThaiWords splits text into as few words as possible, leaving out of them
// as few characters as possible. What is not a known word, such as a foreign
// name, is kept together with the words next to it, because they are often a
// part of it that happens to look like a word.
func splitThaiWords(text []rune) []string {
	const (
		maxWordLength = 20
		wordCost      = 1
		unknownCost   = 100 // per character
	)
	type split struct {
		cost  int
		start int // of the last word
		known bool
	}

	best := make([]split, len(text)+1) // best[i] is how to split text[:i]
	for end := 1; end <= len(text); end++ {
		// Without a better option, the last character is not part of a word.
		best[end] = split{cost: best[end-1].cost + unknownCost, start: end - 1}
		if end < len(text) && !canCutThai(text[end-1], text[end]) {
			continue
		}
		for start := max(0, end-maxWordLength); start < end; start++ {
			if start > 0 && !canCutThai(text[start-1], text[start]) {
				continue
			}
			cost := best[start].cost + wordCost
			// Among equals, the last word is the shortest: "บอก ว่า", not "บอ กว่า".
			if cost <= best[end].cost && thaiWords()[string(text[start:end])] {
				best[end] = split{cost: cost, start: start, known: true}
			}
		}
	}

	var words []string
	wordEnd := len(text)
	for end := len(text); end > 0; end = best[end].start {
		start := best[end].start
		if start == 0 || best[start].known && best[end].known {
			words = append(words, string(text[start:wordEnd]))
			wordEnd = start
		}
	}
	slices.Reverse(words)
	return words
}

// canCutThai tells whether a word can end in left and the next one start with
// right: some vowels go before their consonant, and others after it.
func canCutThai(left, right rune) bool {
	return !strings.ContainsRune("เแโใไ", left) &&
		!strings.ContainsRune("ะาำๅๆฯ", right) && !unicode.IsMark(right)
}
