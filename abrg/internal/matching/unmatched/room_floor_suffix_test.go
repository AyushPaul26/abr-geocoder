package unmatched

import (
	"slices"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/normalize"
)

// Use a synthetic place and a fixed residential-number match. This tests the
// normalization and unmatched-token boundary without an address database.
func TestRoomAndFloorSuffixAfterResidentialNumber(t *testing.T) {
	const place = "サンプル町"
	const matched = place + "23-21"
	tests := []struct {
		name, input string
		want        []string
	}{
		{"room", "２３番２１号の３０１号室", []string{"301号室"}},
		{"floor", "２３番２１号の２階", []string{"2階"}},
		{"katakana no", "23番21号ノ301号室", []string{"301号室"}},
		{"banchi", "23番地21号の301号室", []string{"301号室"}},
		{"banchi floor", "23番地21号の2階", []string{"2階"}},
		{"direct room", "23番21号301号室", []string{"301号室"}},
		{"hyphenated room", "23番21号-301号室", []string{"-301号室"}},
		{"building", "23番21号サンプルビル", []string{"サンプルビル"}},
		{"no suffix", "23番21号", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			normalized, _, err := normalize.NormalizeAddressText(place + tt.input)
			if err != nil {
				t.Fatal(err)
			}
			got := ExtractUnmatchedParts(Addresses{Normalized: normalized, Matched: matched, Search: matched})
			if !slices.Equal(got, tt.want) {
				t.Errorf("normalized %q: unmatched = %q, want %q", normalized, got, tt.want)
			}
		})
	}
}
