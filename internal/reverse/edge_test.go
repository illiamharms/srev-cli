package reverse

import "testing"

func TestWordsPreservesOrderOfFields(t *testing.T) {
	got := Words("one  two   three")
	want := "three two one"
	if got != want {
		t.Fatalf("Words = %q, want %q", got, want)
	}
}

func TestRunesUnicodeLetters(t *testing.T) {
	got := Runes("aébc")
	want := "cbéa"
	if got != want {
		t.Fatalf("Runes = %q, want %q", got, want)
	}
}
