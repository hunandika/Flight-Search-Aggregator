package repository

import "testing"

func TestCityByIATA(t *testing.T) {
	cases := map[string]string{
		"CGK": "Jakarta",
		"DPS": "Denpasar",
		"SUB": "Surabaya",
		"SOC": "Surakarta",
		"UPG": "Ujung Pandang",
	}
	for code, want := range cases {
		if got := CityByIATA(code); got != want {
			t.Fatalf("%s: got %q want %q", code, got, want)
		}
	}
	if CityByIATA("ZZZ") != "" {
		t.Fatal("unknown code should be empty")
	}
}
