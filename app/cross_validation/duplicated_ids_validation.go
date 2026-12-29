package cross_validation

import "wrench/app/manifest"

// Return each duplicate once, in the order of its second occurrence.
func duplicateIdsValid[T manifest.HasId](items []T) []string {
	if len(items) < 2 {
		return nil
	}
	seen := make(map[string]bool, len(items))
	var result []string
	for _, item := range items {
		id := item.GetId()
		reported, exists := seen[id]
		if reported {
			continue
		}
		if exists {
			result = append(result, id)
		}
		seen[id] = exists
	}
	return result
}
