package segment

import (
	"reflect"
	"testing"
)

func spoken(words ...string) []Token {
	var toks []Token
	for i, w := range words {
		toks = append(toks, Token{Text: w, Start: float64(i), End: float64(i + 1)})
	}
	return toks
}

func TestFinalsCorrect(t *testing.T) {
	for name, c := range map[string]struct {
		rough     string
		final     []Token
		committed []string
		settled   []Settled
		after     []string
		pending   string
	}{
		"each sentence takes its part": {
			"what if not having it under mines our health. On motivated all day. ", spoken("What if", " not having", " it undermines", " our health.", " Unmotivated", " all day. "),
			[]string{"what if not having it under mines our health.", "On motivated all day."},
			[]Settled{{1, "What if not having it undermines our health."}, {2, "Unmotivated all day."}}, nil, "",
		},
		"numbers written out": {
			"2011년 주가 보여드릴 겁니다. ", spoken("이천십일 년", " 주가", " 보여드릴", " 겁니다. "),
			[]string{"2011년 주가 보여드릴 겁니다."}, []Settled{{1, "이천십일 년 주가 보여드릴 겁니다."}}, nil, "",
		},
		"a part ends with its sentence, not inside a word": {
			"나 바이오 있어. It 뭐예요. ", spoken("나", " 바이오", " 있잖아.", " 바이오", "가", " 뭐예요?"),
			[]string{"나 바이오 있어.", "It 뭐예요."}, []Settled{{1, "나 바이오 있잖아."}, {2, "바이오가 뭐예요?"}}, nil, "",
		},
		"words the rough pass missed go to one sentence": {
			"さあ、だんだん、お食べ。イ。あ。今年は作物もうダメだな。それなんでわかる。覚えてないよ。",
			spoken("さあ、", "どんどん", "お食べ。", "い、", "イナゴ？", "トップ", "ひとふり。", "うわっつー！", "あー、", "今年は", "作物", "もう", "ダメだな。", "それ、", "なんで", "わかる？", "覚えて", "ないよ。"),
			[]string{"さあ、だんだん、お食べ。", "イ。", "あ。", "今年は作物もうダメだな。", "それなんでわかる。", "覚えてないよ。"},
			[]Settled{{1, "さあ、どんどんお食べ。"}, {2, "い、イナゴ？"}, {3, "トップひとふり。うわっつー！"}, {4, "あー、今年は作物もうダメだな。"}, {5, "それ、なんでわかる？"}, {6, "覚えてないよ。"}}, nil, "",
		},
		"what follows is a new sentence": {
			"she got marred. And then", spoken("She got", " married.", " And then", " she left."),
			[]string{"she got marred."}, []Settled{{1, "She got married."}}, []string{"And then she left."}, "",
		},
		"a final with no words keeps the sentence": {
			"ふふふふ。", nil, []string{"ふふふふ。"}, []Settled{{1, ""}}, nil, "",
		},
		"another text keeps the sentence and adds its own": {
			"こんにちは。", spoken("危険な", "香りが", "する。"), []string{"こんにちは。"}, []Settled{{1, ""}}, []string{"危険な香りがする。"}, "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := New(Config{CommitVolatileSentences: true, FinalsEndUtterances: true, FinalsCorrect: true})
			texts := func(acts []Action, unsettled bool) (out []string) {
				for _, a := range acts {
					if a.Commit.Unsettled != unsettled {
						t.Errorf("%q: unsettled %v", a.Commit.Text, a.Commit.Unsettled)
					}
					out = append(out, a.Commit.Text)
				}
				return out
			}
			if got := texts(s.Volatile([]Token{{Text: c.rough}}, 5, 0), true); !reflect.DeepEqual(got, c.committed) {
				t.Fatalf("committed %q, want %q", got, c.committed)
			}
			if got := s.Settled(); got != nil {
				t.Errorf("settled before the final: %v", got)
			}
			if got := texts(s.Final(c.final), false); !reflect.DeepEqual(got, c.after) {
				t.Errorf("after the final %q, want %q", got, c.after)
			}
			if got := s.Settled(); !reflect.DeepEqual(got, c.settled) {
				t.Errorf("settled %+v, want %+v", got, c.settled)
			}
			if got := s.Pending(); got != c.pending {
				t.Errorf("pending %q", got)
			}
			next := texts(s.Volatile([]Token{{Text: "another one. ", Start: 20}}, 21, 0), true)
			if !reflect.DeepEqual(next, []string{"another one."}) {
				t.Errorf("the next utterance: %q", next)
			}
		})
	}
}

func TestOtherFinalsSettleNothing(t *testing.T) {
	s := New(Config{CommitVolatileSentences: true, FinalsEndUtterances: true})
	acts := s.Volatile([]Token{{Text: "she got marred. "}}, 5, 0)
	s.Final(spoken("She got", " married. "))
	if len(acts) != 1 || acts[0].Commit.Unsettled || s.Settled() != nil {
		t.Errorf("%+v, %v", acts, s.Settled())
	}
}

func TestBoundary(t *testing.T) {
	toks := spoken("좋을텐데.", " 바이오", "가", " 뭐예요?", " 그", " 반도체를", " 만드는", " 회사", "들이", " 많은데", " 요즘")
	for k, want := range map[int]int{1: 1, 2: 1, 3: 4, 4: 4, 8: 9, 9: 9} {
		if got := boundary(toks, k); got != want {
			t.Errorf("%d: %d, want %d", k, got, want)
		}
	}
	if got := boundary(spoken("危険な", "香りが", "する"), 2); got != 2 {
		t.Errorf("no marks nor spaces: %d", got)
	}
}
