package intel

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseSelector reads an entry of an intel alias into a filter: facets
// joined with &, such as country:DE, asn:3320 (or AS3320),
// service:aws&region:eu-central-1, category:c2&confidence:80 or
// source:feodo-tracker.
func ParseSelector(entry string) (Filter, error) {
	var f Filter
	if strings.TrimSpace(entry) == "" {
		return f, fmt.Errorf("intel: an empty selector")
	}
	for _, part := range strings.Split(entry, "&") {
		key, val, ok := strings.Cut(strings.TrimSpace(part), ":")
		val = strings.TrimSpace(val)
		if !ok || val == "" {
			return f, fmt.Errorf("intel: %q is not facet:value", part)
		}
		switch strings.ToLower(key) {
		case "country":
			if len(val) != 2 {
				return f, fmt.Errorf("intel: %q is not a two-letter country code", val)
			}
			f.Country = strings.ToUpper(val)
		case "asn":
			n, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(val), "AS"), 10, 32)
			if err != nil || n == 0 {
				return f, fmt.Errorf("intel: %q is not an AS number", val)
			}
			f.ASN = uint32(n)
		case "service":
			f.Service = strings.ToLower(val)
		case "region":
			f.Region = strings.ToLower(val)
		case "category":
			if !ValidCategory(Category(val)) {
				return f, fmt.Errorf("intel: %q is not a threat category", val)
			}
			f.Category = Category(val)
		case "confidence":
			n, err := strconv.Atoi(val)
			if err != nil || n < 1 || n > 100 {
				return f, fmt.Errorf("intel: confidence %q is not 1 to 100", val)
			}
			f.MinConfidence = uint8(n)
		case "source":
			f.Sources = append(f.Sources, val)
		default:
			return f, fmt.Errorf("intel: unknown facet %q", key)
		}
	}
	return f, nil
}
