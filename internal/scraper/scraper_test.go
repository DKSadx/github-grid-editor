package scraper

import "testing"

func TestComputeLevels_AllZeroCountsStayZero(t *testing.T) {
	got := ComputeLevels(map[string]int{
		"2024-01-01": 0,
		"2024-01-02": 0,
	})

	for date, level := range got {
		if level != 0 {
			t.Fatalf("ComputeLevels()[%q] = %d, want 0", date, level)
		}
	}
}

func TestComputeLevels_PixelArtPaletteMapsToFourLevels(t *testing.T) {
	got := ComputeLevels(map[string]int{
		"2024-01-01": 0,
		"2024-01-02": 5,
		"2024-01-03": 15,
		"2024-01-04": 30,
		"2024-01-05": 50,
	})

	want := map[string]int{
		"2024-01-01": 0,
		"2024-01-02": 1,
		"2024-01-03": 2,
		"2024-01-04": 3,
		"2024-01-05": 4,
	}

	for date, level := range want {
		if got[date] != level {
			t.Fatalf("ComputeLevels()[%q] = %d, want %d", date, got[date], level)
		}
	}
}
