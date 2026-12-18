package kit

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestOptionTiles(t *testing.T) {
	clicked := -2
	tt := ui.NewTester(func(c *ui.Context) {
		Paper(c)
		Card(c).Children(func() {
			clicked = max(clicked, OptionTiles(c, []Option{
				{Key: "2b", On: true, Title: "2B", Amount: "1.6 GB", Meta: []string{"Quicker"}, Action: func() { Caption(c, "Downloaded") }},
				{Key: "9b", Off: true, Title: "9B", Amount: "6.0 GB", Action: func() { Button(c, Plain, Small, nil, "Download") }},
				{Key: "35b", Title: "35B"},
			}))
		})
	}, 720, 320)
	tt.Frame()
	tt.Frame()
	two, _ := tt.Find("2B")
	nine, _ := tt.Find("9B")
	if two.Y != nine.Y || nine.X <= two.X {
		t.Errorf("tiles side by side: 2B at %v, 9B at %v", two, nine)
	}
	if err := tt.Click("9B"); err != nil {
		t.Fatal(err)
	}
	if clicked != -1 {
		t.Fatalf("an Off tile chosen: %d", clicked)
	}
	if err := tt.Click("35B"); err != nil {
		t.Fatal(err)
	}
	if clicked != 2 {
		t.Errorf("chosen %d", clicked)
	}
}

func TestOptionOff(t *testing.T) {
	clicked := -2
	tt := ui.NewTester(func(c *ui.Context) {
		Paper(c)
		OptionsCard(c).Children(func() {
			clicked = max(clicked, Options(c, []Option{
				{Key: "2b", Title: "2B", Amount: "1.6 GB", Meta: []string{"Quicker"}},
				{Key: "9b", Title: "9B", Off: true, Warn: true, Meta: []string{"Needs 16 GB of memory"}},
			}))
		})
	}, 480, 320)
	tt.Frame()
	if err := tt.Click("9B"); err != nil {
		t.Fatal(err)
	}
	if clicked != -1 {
		t.Fatalf("an Off row chosen: %d", clicked)
	}
	if err := tt.Click("2B"); err != nil {
		t.Fatal(err)
	}
	if clicked != 0 {
		t.Errorf("chosen %d", clicked)
	}
}
