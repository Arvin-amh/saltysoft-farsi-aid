package main

import (
	"testing"
)

func TestTokenize(t *testing.T) {
	got := Tokenize("تست توکنایزر")
	want := []Token{
		{0, 5, "تست"},
		{7, 23, "توکنایزر"},
	}

	if len(got) != len(want) {
		t.Errorf("got %d, want %d", len(got), len(want))
	}
	for i, q := range got {
		if q.Start != want[i].Start && q.End != want[i].End && q.Word != want[i].Word {
			t.Errorf("got %+v, wanted %+v", got, want)
		}
	}
}

func TestFilterUnnecessary(t *testing.T) {
	got := FilterUnnecessary(Tokenize("سلام از ما است"))
	want := []Token{
		{0, 7, "سلام"},
		{14, 17, "ما"},
	}

	if len(got) != len(want) {
		t.Errorf("got %d, want %d", len(got), len(want))
	}
	for i, q := range got {
		if q.Start != want[i].Start && q.End != want[i].End && q.Word != want[i].Word {
			t.Errorf("got %+v, wanted %+v", got, want)
		}
	}
}
