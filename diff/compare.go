package diff

import "fmt"

// Compare two config files and return semantic changes.
func Compare(file1, file2 string) ([]Change, error) {
	m1, err := Parse(file1)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", file1, err)
	}
	m2, err := Parse(file2)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", file2, err)
	}

	var results []Change
	compareMaps(m1, m2, "", &results)
	return results, nil
}

func compareMaps(a, b map[string]interface{}, prefix string, results *[]Change) {
	// Removed or modified keys
	for k, v1 := range a {
		path := joinPath(prefix, k)
		v2, ok := b[k]
		if !ok {
			*results = append(*results, Change{
				Path:     path,
				Type:     Removed,
				Key:      k,
				OldValue: v1,
				NewValue: nil,
				Severity: classifyRemoval(path, v1),
			})
			continue
		}
		if subMap1, ok1 := v1.(map[string]interface{}); ok1 {
			if subMap2, ok2 := v2.(map[string]interface{}); ok2 {
				compareMaps(subMap1, subMap2, path, results)
				continue
			}
		}
		if fmt.Sprintf("%v", v1) != fmt.Sprintf("%v", v2) {
			*results = append(*results, Change{
				Path:     path,
				Type:     Modified,
				Key:      k,
				OldValue: v1,
				NewValue: v2,
				Severity: classifyModification(path, v1, v2),
			})
		}
	}

	// Added keys
	for k, v2 := range b {
		path := joinPath(prefix, k)
		if _, ok := a[k]; !ok {
			*results = append(*results, Change{
				Path:     path,
				Type:     Added,
				Key:      k,
				OldValue: nil,
				NewValue: v2,
				Severity: classifyAddition(path, v2),
			})
		}
	}
}

func joinPath(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}
