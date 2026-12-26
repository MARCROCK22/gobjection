package main

import (
	"slices"
	"strings"
	"testing"
)

func TestPaginate(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{"nothing to say", " \n\n ", nil},
		{"one line", "Objection!", []string{"Objection!"}},
		{
			"words are not split between lines",
			"The witness says that she saw the defendant running out of the back door",
			[]string{"The witness says that she saw\nthe defendant running out of\nthe back door"},
		},
		{
			"unless they are wider than a line",
			"I say NOOOOOOOOOOOOOOOOOOOOOOOO and go",
			[]string{"I say\nNOOOOOOOOOOOOOOOOOO\nOOOOOO and go"},
		},
		{
			"the three lines are used, even if a single one is left",
			"The witness says that she saw the defendant leave through the back door of the building before midnight.",
			[]string{
				"The witness says that she saw\nthe defendant leave through the\nback door of the building before",
				"midnight.",
			},
		},
		{
			"a short sentence can have its own page",
			"The witness says that she saw the defendant running out of the back door last night. I don't believe it!",
			[]string{
				"The witness says that she saw\nthe defendant running out of\nthe back door last night.",
				"I don't believe it!",
			},
		},
		{
			"a page does not end with the start of a sentence",
			"The witness says that she saw the defendant running out of the back door last night. I don't believe it, because it was already locked.",
			[]string{
				"The witness says that she saw\nthe defendant running out of\nthe back door last night.",
				"I don't believe it, because it\nwas already locked.",
			},
		},
		{
			"unless the sentence starts before the last line",
			"The witness saw the defendant. Then he locked the back door of the building and walked home as if nothing had happened.",
			[]string{
				"The witness saw the defendant.\nThen he locked the back door\nof the building and walked home",
				"as if nothing had happened.",
			},
		},
		{
			"abbreviations and ellipses do not end a sentence",
			"With your permission, Your Honor, I would like to call my next witness... a Mr. Edgeworth, who was there on the night of the crime.",
			[]string{
				"With your permission, Your\nHonor, I would like to call my\nnext witness... a Mr. Edgeworth,",
				"who was there on the night of\nthe crime.",
			},
		},
		{
			"Spanish sentences can start with a mark",
			"El testigo dice que vio al acusado salir corriendo por la puerta de atrás. ¡Yo no me lo creo!",
			[]string{
				"El testigo dice que vio al\nacusado salir corriendo por la\npuerta de atrás.",
				"¡Yo no me lo creo!",
			},
		},
		{
			"line breaks are kept",
			"Evidence:\r\n- The  knife\r\n- The photo",
			[]string{"Evidence:\n- The knife\n- The photo"},
		},
		{
			"paragraphs start on a new page",
			"First idea.\n \nSecond idea.",
			[]string{"First idea.", "Second idea."},
		},
		{
			"what the font cannot draw is removed",
			"So funny 😂😂 I\u200b love it ❤️\n👩‍⚖️\n1️⃣ cafe\u0301",
			[]string{"So funny I love it\n1 café"},
		},
		{
			"Japanese is cut without spaces but respecting its punctuation",
			"被告人は昨夜の九時に裏口から出て行ったと証人は言いました。「異議あり！」と弁護士は叫んだ。しかし裁判長は首を横に振って何も言わなかった。",
			[]string{
				"被告人は昨夜の九時に裏口から出て行っ\nたと証人は言いました。「異議あり！」\nと弁護士は叫んだ。",
				"しかし裁判長は首を横に振って何も言わ\nなかった。",
			},
		},
		{
			"Korean and Greek are cut between words",
			"증인은 피고인이 뒷문으로 나가는 것을 보았다고 말했습니다. Ο μάρτυρας είδε τον κατηγορούμενο.",
			[]string{
				"증인은 피고인이 뒷문으로 나가는\n것을 보았다고 말했습니다. Ο\nμάρτυρας είδε τον",
				"κατηγορούμενο.",
			},
		},
		{
			"Arabic questions end sentences too",
			"هل رأى الشاهد المتهم وهو يخرج من الباب الخلفي للمبنى في تلك الليلة المظلمة؟ لا أصدق ذلك أبدا يا سيدي القاضي.",
			[]string{
				"هل رأى الشاهد المتهم وهو يخرج\nمن الباب الخلفي للمبنى في تلك\nالليلة المظلمة؟",
				"لا أصدق ذلك أبدا يا سيدي\nالقاضي.",
			},
		},
		{
			"Hindi sentences have their own full stop",
			"गवाह कहता है कि उसने आरोपी को पिछले दरवाज़े से भागते हुए देखा था जब सब लोग सो रहे थे। मुझे इस बात पर बिल्कुल यक़ीन नहीं है क्योंकि दरवाज़ा बंद था।",
			[]string{
				"गवाह कहता है कि उसने आरोपी को\nपिछले दरवाज़े से भागते हुए देखा था जब\nसब लोग सो रहे थे।",
				"मुझे इस बात पर बिल्कुल यक़ीन नहीं है\nक्योंकि दरवाज़ा बंद था।",
			},
		},
		{
			"Thai is cut between words",
			"พยานบอกว่าเห็นจำเลยออกจากอาคารทางประตูหลังตอนเที่ยงคืนแต่ฉันไม่เชื่อเลย",
			[]string{"พยานบอกว่าเห็นจำเลยออกจาก\nอาคารทางประตูหลังตอนเที่ยงคืนแต่\nฉันไม่เชื่อเลย"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, page := range paginate(textFont(), test.content) {
				got = append(got, page.Text)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("got %q\nwant %q", got, test.want)
			}
		})
	}
}

// Only the last page may have fewer lines than the ones that fit.
func TestPagesAreFull(t *testing.T) {
	texts := []string{
		"The witness saw the defendant. Then he locked the door! And who walked home as if nothing had happened? I don't know, Mr. Wright. ",
		"証人は言いました。「異議あり！」と弁護士は叫んだ。しかし裁判長は首を横に振って何も言わなかった。",
		"هل رأى الشاهد المتهم وهو يخرج من الباب الخلفي؟ لا أصدق ذلك أبدا يا سيدي القاضي. ",
	}
	for _, text := range texts {
		long := []rune(strings.Repeat(text, 3))
		for length := 1; length <= len(long); length += 3 {
			pages := paginate(textFont(), string(long[:length]))
			for i, page := range pages[:len(pages)-1] {
				if lines := strings.Count(page.Text, "\n") + 1; lines != linesPerPage {
					t.Fatalf("page %d of %q has %d lines: %q", i+1, string(long[:length]), lines, page.Text)
				}
			}
		}
	}
}

func TestLongWordKeepsVowels(t *testing.T) {
	word := strings.Repeat("ฃำ", 100) // not a real word, so it is not divided
	text := ""
	for _, page := range paginate(textFont(), word) {
		for line := range strings.SplitSeq(page.Text, "\n") {
			if strings.HasPrefix(line, "ำ") {
				t.Errorf("line %q starts with the vowel of the previous one", line)
			}
			text += line
		}
	}
	if text != word {
		t.Errorf("got %q, want %q", text, word)
	}
}
