package scraper

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const userAgent = "github-grid-editor/1.0"

// FetchContributions fetches and parses the public GitHub contribution graph
// for the given username. Returns a map of "YYYY-MM-DD" → raw contribution count.
func FetchContributions(username string) (map[string]int, error) {
	url := fmt.Sprintf("https://github.com/users/%s/contributions", username)

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching contributions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("GitHub user %q not found", username)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}

	return parseContributions(resp.Body)
}

// parseContributions parses the HTML from the GitHub contributions fragment,
// extracting data-date and data-count attributes from contribution cells.
func parseContributions(r io.Reader) (map[string]int, error) {
	result := make(map[string]int)

	tokenizer := html.NewTokenizer(r)
	for {
		tt := tokenizer.Next()
		switch tt {
		case html.ErrorToken:
			if tokenizer.Err() == io.EOF {
				if len(result) == 0 {
					return nil, fmt.Errorf("could not find contribution data in HTML response")
				}
				return result, nil
			}
			return nil, fmt.Errorf("parsing HTML: %w", tokenizer.Err())

		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := tokenizer.TagName()
			tagName := string(name)

			// Look for <td> elements with contribution data
			if (tagName == "td") && hasAttr {
				var date string
				var count int
				hasDate := false
				hasCount := false

				for hasAttr {
					var key, val []byte
					key, val, hasAttr = tokenizer.TagAttr()
					attrKey := string(key)
					attrVal := string(val)

					if attrKey == "data-date" {
						date = attrVal
						hasDate = true
					} else if attrKey == "data-count" {
						c, err := strconv.Atoi(attrVal)
						if err == nil && c >= 0 {
							count = c
							hasCount = true
						}
					}
				}

				if hasDate && hasCount && isValidDate(date) {
					result[date] = count
				}
			}
		}
	}
}

// ComputeLevels converts a map of "YYYY-MM-DD" → raw contribution count into
// "YYYY-MM-DD" → level (0-4) using GitHub's quartile-based coloring formula.
//
// Formula:
//   - Level 0: count == 0
//   - Level 1: 0 < count <= Q1
//   - Level 2: Q1 < count <= Q2
//   - Level 3: Q2 < count <= Q3
//   - Level 4: count > Q3
//
// Quartiles are computed only over non-zero days.
func ComputeLevels(counts map[string]int) map[string]int {
	// Collect non-zero counts for quartile computation.
	nonZero := make([]float64, 0, len(counts))
	for _, c := range counts {
		if c > 0 {
			nonZero = append(nonZero, float64(c))
		}
	}

	levels := make(map[string]int, len(counts))

	if len(nonZero) == 0 {
		for date := range counts {
			levels[date] = 0
		}
		return levels
	}

	sort.Float64s(nonZero)
	q1 := percentile(nonZero, 25)
	q2 := percentile(nonZero, 50)
	q3 := percentile(nonZero, 75)

	for date, count := range counts {
		switch {
		case count == 0:
			levels[date] = 0
		case float64(count) <= q1:
			levels[date] = 1
		case float64(count) <= q2:
			levels[date] = 2
		case float64(count) <= q3:
			levels[date] = 3
		default:
			levels[date] = 4
		}
	}

	return levels
}

// percentile returns the p-th percentile (0–100) of a sorted slice using
// linear interpolation between adjacent values.
func percentile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	idx := p / 100.0 * float64(n-1)
	lo := int(math.Floor(idx))
	hi := lo + 1
	if hi >= n {
		return sorted[n-1]
	}
	frac := idx - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

// isValidDate checks if the string is a valid YYYY-MM-DD date.
func isValidDate(s string) bool {
	if len(s) != 10 {
		return false
	}
	parts := strings.Split(s, "-")
	if len(parts) != 3 {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}
