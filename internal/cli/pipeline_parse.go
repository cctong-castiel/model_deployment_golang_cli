package cli

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseMecIDs parses a comma-separated list of MEC IDs.
func ParseMecIDs(mecIDs string) ([]int, error) {
	if strings.TrimSpace(mecIDs) == "" {
		return nil, fmt.Errorf("missing required flag --mecIDs (comma-separated integers, e.g. --mecIDs=21344,2136)")
	}

	var ids []int
	for _, s := range strings.Split(mecIDs, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("invalid mecID %q: %w", s, err)
		}
		ids = append(ids, n)
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no valid mecIDs provided")
	}
	return ids, nil
}
