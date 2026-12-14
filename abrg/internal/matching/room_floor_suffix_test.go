package matching

import (
	"slices"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

func TestMatchRoomAndFloorSuffixAfterResidentialNumber(t *testing.T) {
	const place = "東京都千代田区紀尾井町"
	const matched = place + "1-3"
	tests := []struct {
		name, input string
		want        []string
	}{
		{"room", "１番３号の３０１号室", []string{"301号室"}},
		{"floor", "１番３号の２階", []string{"2階"}},
		{"katakana no", "1番3号ノ301号室", []string{"301号室"}},
		{"banchi", "1番地3号の301号室", []string{"301号室"}},
		{"banchi floor", "1番地3号の2階", []string{"2階"}},
		{"direct room", "1番3号301号室", []string{"301号室"}},
		{"building", "1番3号サンプルビル", []string{"サンプルビル"}},
		{"no suffix", "1番3号", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matcher, _ := newStubMatcher()
			resp, err := matcher.Match(t.Context(), model.MatchQuery{
				Address: place + tt.input, Category: model.CategoryAll, Pref: model.All, Limit: 1,
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(resp.Features) != 1 {
				t.Fatalf("got %d features, want 1", len(resp.Features))
			}
			result := resp.Features[0]
			if result.MatchedAddress != matched || result.MatchLevel != "rsdtdsp_rsdt" {
				t.Errorf("match = %q (%s), want %q (rsdtdsp_rsdt)", result.MatchedAddress, result.MatchLevel, matched)
			}
			if !slices.Equal(result.UnmatchedAddress, tt.want) {
				t.Errorf("unmatched = %q, want %q", result.UnmatchedAddress, tt.want)
			}
		})
	}
}
