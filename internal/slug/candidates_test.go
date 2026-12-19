package slug

import (
	"slices"
	"strings"
	"testing"
)

func TestCandidates(t *testing.T) {
	got := slices.Collect(Candidates("Север", "seller-b", 0))
	want := []string{"sever", "sever-seller", "sever-2", "sever-3", "sever-4", "sever-5", "sever-6", "sever-7", "sever-8", "sever-9"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
	if got := slices.Collect(Candidates("Север", "seller-b", 2)); got[0] != "sever-2" || len(got) != 8 {
		t.Fatalf("skip 2: %v", got)
	}
	if got := slices.Collect(Candidates("Север", "seller-b", 50)); !slices.Equal(got, []string{"sever-9"}) {
		t.Fatalf("skip beyond end: %v", got)
	}
	if got := slices.Collect(Candidates("Admin", "ABC-def-123", 0)); got[0] != "shop-abcdef" || got[1] != "shop-abcdef-abcdef" {
		t.Fatalf("reserved name: %v", got)
	}
	long := slices.Collect(Candidates(strings.Repeat("я", 20), "s1", 0)) // yayaya… — 30 символов после обрезки
	for _, c := range long {
		if len(c) > 30 || !Valid(c) {
			t.Fatalf("bad candidate %q", c)
		}
	}
	// итератор останавливается, когда вызывающему хватило
	n := 0
	for range Candidates("Север", "s", 0) {
		n++
		if n == 2 {
			break
		}
	}
	if n != 2 {
		t.Fatal("early break")
	}
}
