package main

import (
	"testing"
	"unicode"
)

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
				if glyph.Shaped != nil {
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

func TestEveryLanguageCanBeDrawn(t *testing.T) {
	for language, text := range map[string]string{
		"Vietnamese": "bạn đã làm điều đó",
		"Romanian":   "știți și voi",
		"Yoruba":     "Èmi kọ́ ni mo jó písà",
		"Hausa":      "ƙona ɗan'uwa",
		"Kazakh":     "әңгіме өткір қой",
		"Hindi":      "मैंने पिज़्ज़ा नहीं जलाया।",
		"Bengali":    "আমি পিৎজা পোড়াইনি",
		"Punjabi":    "ਮੈਂ ਪੀਜ਼ਾ ਨਹੀਂ ਸਾੜਿਆ",
		"Gujarati":   "મેં પિઝા નથી બાળ્યો",
		"Odia":       "ମୁଁ ପିଜା ପୋଡ଼ି ନାହିଁ",
		"Tamil":      "நான் பீட்சாவை எரிக்கவில்லை",
		"Telugu":     "నేను పిజ్జాను కాల్చలేదు",
		"Kannada":    "ನಾನು ಪಿಜ್ಜಾ ಸುಟ್ಟಿಲ್ಲ",
		"Malayalam":  "ഞാൻ പിസ്സ കത്തിച്ചില്ല",
		"Sinhala":    "මම පීසා පුච්චලා නෑ",
		"Khmer":      "ខ្ញុំមិនបានដុតភីហ្សាទេ",
		"Burmese":    "ကျွန်တော် ပီဇာ မရှို့ခဲ့ဘူး",
		"Lao":        "ຂ້ອຍບໍ່ໄດ້ເຜົາ",
		"Tibetan":    "ངས་པི་ཛ་མ་བསྲེགས།",
		"Georgian":   "მე არ დამიწვავს პიცა",
		"Armenian":   "Ես չեմ այրել պիցցան",
		"Amharic":    "ፒዛውን እኔ አላቃጠልኩትም።",
		"Dhivehi":    "އަހަރެން ނުއަންދަން",
		"Cherokee":   "ᎥᏝ ᎠᏴ ᏱᎩ",
	} {
		text := joinAccents(text)
		for _, char := range text {
			if !unicode.IsSpace(char) && !textFont().has(char) {
				t.Errorf("%s: %q (%U) is not drawn", language, char, char)
			}
		}
		glyphs, _ := textFont().layout(text, isRTL(text))
		for _, glyph := range glyphs {
			if glyph.Shaped != nil && glyph.ID == 0 {
				t.Errorf("%s: %q is drawn as an empty box", language, glyph.Char)
			}
		}
	}
}

func TestJoinedLetters(t *testing.T) {
	// Sri, of Sri Lanka: the second letter goes under the first one.
	_, joined := textFont().layout(joinAccents("ශ්\u200dරී"), false)
	_, apart := textFont().layout("ශ්රී", false)
	if joined >= apart {
		t.Errorf("it is %v pixels wide joined, and %v apart", joined, apart)
	}
	if text := textFont().drawable("👩\u200d⚖️ a\u200db"); text != " ab" {
		t.Errorf("got %q", text)
	}
}

func TestLettersAndTheirMarksHaveTheSameTypeface(t *testing.T) {
	// Only Unifont has the first mark, but the other typefaces have the letters.
	for _, text := range []string{"x̄", "а́б", "कि", "ọ́"} {
		chars := []rune(text)
		typefaces := textFont().shapedForEach(chars)
		if typefaces[0] == nil || typefaces[0] != typefaces[1] {
			t.Errorf("the mark of %q is not joined to its letter", text)
		}
		if len(chars) > 2 && !unicode.IsMark(chars[2]) && typefaces[2] != nil {
			t.Errorf("what follows the mark of %q changed too", text)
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
		"އަހަރެން":         true,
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
