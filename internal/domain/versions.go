package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// versionParts reads a version such as 1.3.0 or 3.29.1.0 into its numbers.
func versionParts(version string) ([]int, error) {
	words := strings.Split(strings.TrimSpace(version), ".")
	parts := make([]int, len(words))
	for i, w := range words {
		n, err := strconv.Atoi(w)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("%q is not a version", version)
		}
		parts[i] = n
	}
	return parts, nil
}

// Compare tells whether version a is older than b (-1), the same (0) or newer
// (1). A part that is missing counts as nought, so 1.2 is 1.2.0.
func Compare(a, b string) (int, error) {
	pa, err := versionParts(a)
	if err != nil {
		return 0, err
	}
	pb, err := versionParts(b)
	if err != nil {
		return 0, err
	}
	for i := 0; i < max(len(pa), len(pb)); i++ {
		x, y := partAt(pa, i), partAt(pb, i)
		if x < y {
			return -1, nil
		}
		if x > y {
			return 1, nil
		}
	}
	return 0, nil
}

func partAt(parts []int, i int) int {
	if i < len(parts) {
		return parts[i]
	}
	return 0
}
