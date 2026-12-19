package slug

import "testing"

func TestFrom(t *testing.T) {
	cases := map[string]string{
		"ИП Иванов Сергей":   "ip-ivanov-sergey",
		"Север & Co.":        "sever-co",
		"  --Магазин №1--  ": "magazin-1",
		"ab":                 "",
		"Щука ёжик":          "schuka-ezhik",
		"Очень длинное название магазина одежды": "ochen-dlinnoe-nazvanie-magazin",
	}
	for in, want := range cases {
		if got := From(in); got != want {
			t.Errorf("From(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValid(t *testing.T) {
	for s, want := range map[string]bool{"sever": true, "api": false, "-ab": false, "ab": false, "a-b-c": true, "Abc": false} {
		if Valid(s) != want {
			t.Errorf("Valid(%q) != %v", s, want)
		}
	}
}
