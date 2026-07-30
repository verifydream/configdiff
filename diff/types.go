package diff

import "fmt"

type Change struct {
	Path     string
	Type     ChangeType
	Key      string
	OldValue interface{}
	NewValue interface{}
	Severity Severity
}

type ChangeType int

const (
	Added ChangeType = iota
	Removed
	Modified
)

func (ct ChangeType) String() string {
	switch ct {
	case Added:
		return "added"
	case Removed:
		return "removed"
	case Modified:
		return "modified"
	}
	return "unknown"
}

func (ct ChangeType) Symbol() string {
	switch ct {
	case Added:
		return "+"
	case Removed:
		return "-"
	case Modified:
		return "~"
	}
	return "?"
}

func (c Change) FormatTerminal() string {
	return fmt.Sprintf("%s [%s] %s %s: %v → %v",
		c.Severity.Icon(),
		c.Severity,
		c.Type.Symbol(),
		c.Path,
		c.OldValue,
		c.NewValue,
	)
}
