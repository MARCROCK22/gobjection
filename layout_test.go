package main

import "testing"

func TestLayoutOrder(t *testing.T) {
	tests := []struct {
		name string
		line string
		rtl  bool
		want string // as seen from left to right
	}{
		{"left to right", "Hello (ab)", false, "Hello (ab)"},
		{"right to left", "שלום עולם!", true, "!םלוע םולש"},
		{"numbers keep their order", "שלום 123", true, "123 םולש"},
		{"other scripts keep their order", "אני Phoenix Wright.", true, ".Phoenix Wright ינא"},
		{"a line can start with another script", "Phoenix אמר", true, "רמא Phoenix"},
		{"inside a text from left to right", "Says שלום 12 עולם and go", false, "Says םלוע 12 םולש and go"},
		{"what follows a number is not nested", "Says שלום 12% and go", false, "Says 12% םולש and go"},
		{"a number after a closed bracket", "(שלום) 12 50% y", false, "(םולש) 50% 12 y"},
		{"brackets are mirrored", "א (ב)", true, "(ב) א"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			glyphs, width := textFont().layout(test.line, test.rtl)
			got := ""
			for i, glyph := range glyphs {
				if glyph.Offset.X > width || i > 0 && glyph.Offset.X <= glyphs[i-1].Offset.X {
					t.Errorf("glyph %d is not after the previous one", i)
				}
				if glyph.Shaped {
					got += string([]rune(test.line)[glyph.Index])
				} else {
					got += string(glyph.Char)
				}
			}
			if got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestChinese(t *testing.T) {
	// The last three are not used in Japanese.
	for _, char := range "我有罪异议说" {
		if !textFont().has(char) {
			t.Errorf("%c is drawn as an empty box", char)
		}
	}
}

func TestIsRTL(t *testing.T) {
	for text, want := range map[string]bool{
		"":                 false,
		"123":              false,
		"Says שלום and go": false,
		"Phoenix אמר שלום": true,
		"Phoenix שלום":     false,
		"اعتراض! Phoenix":  true,
	} {
		if got := isRTL(text); got != want {
			t.Errorf("isRTL(%q) = %v", text, got)
		}
	}
}

func TestTypingSteps(t *testing.T) {
	// The Thai tone and vowel marks are typed with their consonant.
	steps := Page{Text: "aที่b"}.typingSteps()
	want := []int{0, 1, 4, 5}
	if len(steps) != len(want) {
		t.Fatalf("got %v, want %v", steps, want)
	}
	for i := range want {
		if steps[i] != want[i] {
			t.Fatalf("got %v, want %v", steps, want)
		}
	}
}
