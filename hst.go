package homo_sapiens_time

import (
	"fmt" // For console.error equivalent
	"regexp"
	"sort"    // For sorting units
	"strconv" // For parsing integers
	"strings"
	"time"
)

// timeConstants maps unit abbreviations to their millisecond values.
var timeConstants = map[string]int{
	"y":  31557600000,
	"mo": 2629800000,
	"w":  604800000,
	"d":  86400000,
	"h":  3600000,
	"m":  60000,
	"s":  1000,
	"ms": 1,
}

// units maps various time unit names to their canonical abbreviations.
var units = map[string]string{
	"years":        "y",
	"year":         "y",
	"y":            "y",
	"months":       "mo",
	"month":        "mo",
	"mo":           "mo",
	"weeks":        "w",
	"week":         "w",
	"w":            "w",
	"days":         "d",
	"day":          "d",
	"d":            "d",
	"hours":        "h",
	"hour":         "h",
	"h":            "h",
	"minutes":      "m",
	"minute":       "m",
	"m":            "m",
	"seconds":      "s",
	"second":       "s",
	"s":            "s",
	"milliseconds": "ms",
	"millisecond":  "ms",
	"ms":           "ms",
}

// msConversionRegex is a regular expression to parse time strings.
var msConversionRegex = regexp.MustCompile(`((-?\d+)\s*(milliseconds|seconds|minutes|hours|days|weeks|months|years|millisecond|second|minute|hour|day|week|month|year|ms|mo|m|s|h|d|y|w)\s*)`)

// min helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// editDistance calculates the Levenshtein distance between two strings.
func editDistance(s1, s2 string) int {
	s1 = strings.ToLower(s1)
	s2 = strings.ToLower(s2)

	r1 := []rune(s1)
	r2 := []rune(s2)

	costs := make([]int, len(r2)+1)

	for j := 0; j <= len(r2); j++ {
		costs[j] = j
	}

	for i := 1; i <= len(r1); i++ {
		lastValue := i
		for j := 1; j <= len(r2); j++ {
			newValue := costs[j-1]
			if r1[i-1] != r2[j-1] {
				newValue = min(min(newValue, lastValue), costs[j]) + 1
			}
			costs[j-1] = lastValue
			lastValue = newValue
		}
		costs[len(r2)] = lastValue
	}
	return costs[len(r2)]
}

// similarity calculates the similarity between two strings based on edit distance.
func similarity(s1, s2 string) float64 {
	longer := s1
	shorter := s2
	if len(s1) < len(s2) {
		longer = s2
		shorter = s1
	}
	longerLength := float64(len(longer))
	if longerLength == 0 {
		return 1.0
	}
	return (longerLength - float64(editDistance(longer, shorter))) / longerLength
}

// GetMSEquivalent converts a count of a given time unit type to milliseconds.
func GetMSEquivalent(unitType string, count int) int {
	if canonicalType, ok := units[unitType]; ok {
		if constant, ok := timeConstants[canonicalType]; ok {
			return count * constant
		}
	}
	return 0
}

// TimeStringToMs converts a human-readable time string into total milliseconds.
func TimeStringToMs(str string) int {
	var milliseconds int = 0
	matches := msConversionRegex.FindAllStringSubmatch(str, -1)

	for _, match := range matches {
		if len(match) >= 4 { // Ensure all capturing groups are present
			unitType := match[3]
			count, err := strconv.Atoi(match[2]) // Parse int from string
			if err != nil {
				// Handle error, e.g., log it or return an error from the function
				fmt.Printf("Error parsing count '%s': %v", match[2], err)
				continue
			}

			milliseconds += GetMSEquivalent(unitType, count)
		}
	}
	return milliseconds
}

// MsToTimeStringOptions holds options for the MsToTimeString function.
type MsToTimeStringOptions struct {
	Auto      bool
	Units     []string
	ShowEmpty bool
	SortUnits bool
}

// MsToTimeString converts milliseconds to a human-readable time string.
func MsToTimeString(ms int, opts *MsToTimeStringOptions) (string, error) {
	options := MsToTimeStringOptions{
		Auto:      true,
		Units:     []string{"year", "month", "week", "day", "hour", "minute", "second", "ms"}, // Default units for auto
		ShowEmpty: false,
		SortUnits: false,
	}

	if opts != nil {
		if !opts.Auto { // If auto is explicitly false, use provided units or default to h,m,s
			options.Auto = false
			if len(opts.Units) > 0 {
				options.Units = make([]string, len(opts.Units))
				copy(options.Units, opts.Units) // Copy to avoid reference issues
			} else {
				options.Units = []string{"h", "m", "s"}
			}
		} else { // If auto is true or not specified, use auto units
			options.Auto = true
			//options.Units = []string{"y", "mo", "w", "d", "h", "m", "s", "ms"}
		}

		options.ShowEmpty = opts.ShowEmpty
		options.SortUnits = opts.SortUnits
	}

	if options.SortUnits {
		// Custom sort for units based on their order in the 'units' map keys
		// This is a bit tricky as the original JS uses Object.keys(units).indexOf
		// which implies a specific order of keys in the map. Go maps are unordered.
		// We'll define a canonical order for sorting.
		canonicalUnitOrder := []string{"y", "mo", "w", "d", "h", "m", "s", "ms"}
		sort.Slice(options.Units, func(i, j int) bool {
			idxI := -1
			idxJ := -1
			for k, u := range canonicalUnitOrder {
				if u == options.Units[i] {
					idxI = k
				}
				if u == options.Units[j] {
					idxJ = k
				}
			}
			// If a unit is not in canonicalUnitOrder, treat it as last
			if idxI == -1 {
				return false
			}
			if idxJ == -1 {
				return true
			}
			return idxI < idxJ
		})
	}

	timeMap := map[string]int{
		"y":  0,
		"mo": 0,
		"w":  0,
		"d":  0,
		"h":  0,
		"m":  0,
		"s":  0,
		"ms": 0,
	}

	defaultUnits := []string{"y", "mo", "w", "d", "h", "m", "s", "ms"}
	currentUnits := options.Units

	var timeStrBuilder strings.Builder
	runnable := true

	for _, currentUnit := range currentUnits {
		canonicalUnit, unitExists := units[currentUnit]
		if !unitExists {
			maxSimilarity := 0.0
			closestUnit := ""

			for k := range units {
				currentSimilarity := similarity(currentUnit, k)
				if currentSimilarity >= maxSimilarity {
					maxSimilarity = currentSimilarity
					closestUnit = k
				}
			}
			fmt.Printf("Error! Given unit `%s` is not valid.\n       Did you mean `%s`?\n", currentUnit, closestUnit)
			runnable = false
			break // Exit the loop if an invalid unit is found
		}
		// Check if the canonical unit is in the defaultUnits (valid units for calculation)
		isValidForCalculation := false
		for _, du := range defaultUnits {
			if du == canonicalUnit {
				isValidForCalculation = true
				break
			}
		}

		if !isValidForCalculation {
			fmt.Printf("\nError! Canonical unit `%s` derived from `%s` is not a recognized time constant for calculation.\n", canonicalUnit, currentUnit)
			runnable = false
			break
		}
	}

	if !runnable {
		return "", fmt.Errorf("invalid unit provided in options")
	}

	for _, currentUnit := range currentUnits {
		canonicalUnit := units[currentUnit]
		unitMs := timeConstants[canonicalUnit]

		for ms >= unitMs && unitMs > 0 { // unitMs > 0 to prevent infinite loop for 'ms' unit if ms is 0
			ms -= unitMs
			timeMap[canonicalUnit]++
		}

		if options.ShowEmpty {
			timeStrBuilder.WriteString(fmt.Sprintf("%d %s ", timeMap[canonicalUnit], currentUnit))
		} else if timeMap[canonicalUnit] > 0 {
			timeStrBuilder.WriteString(fmt.Sprintf("%d %s ", timeMap[canonicalUnit], currentUnit))
		}
	}

	return strings.TrimSpace(timeStrBuilder.String()), nil
}

// ImpreciseDurationAddedToNow adds a time string duration to the current time.
func ImpreciseDurationAddedToNow(str string) time.Time {
	durationMs := TimeStringToMs(str)
	// Get current time in milliseconds since epoch
	nowMs := time.Now().UnixMilli()
	addedMs := int64(durationMs) + nowMs
	// Convert back to time.Time
	return time.Unix(0, int64(addedMs)*int64(time.Millisecond))
}
