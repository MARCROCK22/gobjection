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
		{"one line", "¡Protesto!", []string{"¡Protesto!"}},
		{
			"words are not split between lines",
			"El testigo afirma que vio al acusado salir por la puerta de atrás corriendo",
			[]string{"El testigo afirma que vio al\nacusado salir por la puerta de\natrás corriendo"},
		},
		{
			"unless they are wider than a line",
			"Digo NOOOOOOOOOOOOOOOOOOOOOOOO y ya",
			[]string{"Digo\nNOOOOOOOOOOOOOOOOOO\nOOOOOO y ya"},
		},
		{
			"the last page does not have a single line",
			"El testigo afirma que vio al acusado salir por la puerta trasera del edificio antes de medianoche.",
			[]string{
				"El testigo afirma que vio al\nacusado salir por la puerta",
				"trasera del edificio antes de\nmedianoche.",
			},
		},
		{
			"unless it is a whole sentence",
			"El testigo dice que vio al acusado salir corriendo por la puerta de atrás. ¡Yo no me lo creo!",
			[]string{
				"El testigo dice que vio al\nacusado salir corriendo por la\npuerta de atrás.",
				"¡Yo no me lo creo!",
			},
		},
		{
			"a page does not end with the start of a sentence",
			"El testigo dice que vio al acusado salir corriendo por la puerta de atrás. Yo no me lo creo, porque a esa hora ya estaba cerrado.",
			[]string{
				"El testigo dice que vio al\nacusado salir corriendo por la\npuerta de atrás.",
				"Yo no me lo creo, porque a\nesa hora ya estaba cerrado.",
			},
		},
		{
			"not even when it is cut shorter",
			"El testigo vio al acusado salir. Después cerró la puerta trasera del edificio y se marchó a su casa.",
			[]string{
				"El testigo vio al acusado salir.",
				"Después cerró la puerta trasera\ndel edificio y se marchó a su\ncasa.",
			},
		},
		{
			"abbreviations and ellipses do not end a sentence",
			"Con la venia, señoría, quisiera llamar al estrado a mi primer testigo... el Sr. Edgeworth, que estaba presente aquella noche en el lugar de los hechos.",
			[]string{
				"Con la venia, señoría, quisiera\nllamar al estrado a mi primer\ntestigo... el Sr. Edgeworth, que",
				"estaba presente aquella noche\nen el lugar de los hechos.",
			},
		},
		{
			"line breaks are kept",
			"Pruebas:\r\n- El  cuchillo\r\n- La foto",
			[]string{"Pruebas:\n- El cuchillo\n- La foto"},
		},
		{
			"paragraphs start on a new page",
			"Primera idea.\n \nSegunda idea.",
			[]string{"Primera idea.", "Segunda idea."},
		},
		{
			"what the font cannot draw is removed",
			"Qué risa 😂😂 te\u200b quiero ❤️\n👩‍⚖️\n1️⃣ cancio\u0301n",
			[]string{"Qué risa te quiero\n1 canción"},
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
				"증인은 피고인이 뒷문으로 나가는\n것을 보았다고 말했습니다.",
				"Ο μάρτυρας είδε τον\nκατηγορούμενο.",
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
