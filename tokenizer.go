package main

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Tokenizer turns a text into the numbers that the model of the sentiments
// understands, which stand for words or pieces of them. It does the same as the
// original one, a "Unigram" of SentencePiece.
type Tokenizer struct {
	pieces       map[string]Piece
	longest      int     // length of the longest piece, in bytes
	unknownScore float64 // of the characters that are not in any piece
}

// Piece is a part of a word. The higher its score, the more common it is.
type Piece struct {
	id    int64
	score float64
}

const (
	startID   = 0
	endID     = 2
	unknownID = 3

	maxTokens = 512 // that the model can read
	wordStart = "▁" // goes before each word
)

// loadTokenizer reads a "tokenizer.json" of Hugging Face.
func loadTokenizer(path string) (*Tokenizer, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config struct {
		Model struct {
			Vocab []vocabEntry `json:"vocab"`
		} `json:"model"`
	}
	if err := json.Unmarshal(text, &config); err != nil {
		return nil, err
	}

	tokenizer := &Tokenizer{pieces: make(map[string]Piece, len(config.Model.Vocab))}
	lowest := 0.0
	for id, entry := range config.Model.Vocab {
		tokenizer.pieces[entry.text] = Piece{id: int64(id), score: entry.score}
		tokenizer.longest = max(tokenizer.longest, len(entry.text))
		lowest = min(lowest, entry.score)
	}
	tokenizer.unknownScore = lowest - 10
	return tokenizer, nil
}

// vocabEntry is written as ["text", score].
type vocabEntry struct {
	text  string
	score float64
}

func (e *vocabEntry) UnmarshalJSON(text []byte) error {
	return json.Unmarshal(text, &[]any{&e.text, &e.score})
}

func (t *Tokenizer) encode(text string) []int64 {
	ids := []int64{startID}
	for _, word := range strings.Fields(normalize(text)) {
		ids = append(ids, t.split(wordStart+word)...)
	}
	ids = ids[:min(len(ids), maxTokens-1)]
	return append(ids, endID)
}

// normalize writes in the same way the characters that mean the same, such as
// "Ａ" and "A", and removes the invisible ones.
func normalize(text string) string {
	text = strings.Map(func(char rune) rune {
		switch {
		case unicode.IsSpace(char), unicode.Is(unicode.Cf, char):
			return ' '
		case unicode.IsControl(char):
			return -1
		}
		return char
	}, text)
	// This one is common in Japanese and the model knows it as it is.
	const wideTilde = "～"
	parts := strings.Split(text, wideTilde)
	for i, part := range parts {
		parts[i] = norm.NFKC.String(part)
	}
	return strings.Join(parts, wideTilde)
}

// split divides a word into the pieces whose scores add up to the most.
func (t *Tokenizer) split(word string) []int64 {
	// The last piece of the best way to split what goes before each byte.
	type step struct {
		start int
		id    int64
		score float64 // of all the pieces so far
	}
	steps := make([]step, len(word)+1)
	for i := range steps[1:] {
		steps[i+1].score = math.Inf(-1)
	}
	for start, char := range word {
		add := func(end int, piece Piece) {
			if score := steps[start].score + piece.score; score > steps[end].score {
				steps[end] = step{start: start, id: piece.id, score: score}
			}
		}
		next := start + max(1, utf8.RuneLen(char))
		if _, known := t.pieces[word[start:next]]; !known {
			add(next, Piece{id: unknownID, score: t.unknownScore})
		}
		for end := next; end <= min(len(word), start+t.longest); end++ {
			if piece, ok := t.pieces[word[start:end]]; ok {
				add(end, piece)
			}
		}
	}

	var ids []int64
	for end := len(word); end > 0; end = steps[end].start {
		id := steps[end].id
		if id == unknownID && len(ids) > 0 && ids[len(ids)-1] == unknownID {
			continue // unknown characters in a row count as one
		}
		ids = append(ids, id)
	}
	slices.Reverse(ids)
	return ids
}
