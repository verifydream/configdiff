package diff

type Severity int

const (
	Safe Severity = iota
	Moderate
	Breaking
)

func (s Severity) String() string {
	switch s {
	case Safe:
		return "safe"
	case Moderate:
		return "moderate"
	case Breaking:
		return "breaking"
	}
	return "unknown"
}

func (s Severity) Icon() string {
	switch s {
	case Safe:
		return "🟢"
	case Moderate:
		return "🟡"
	case Breaking:
		return "🔴"
	}
	return "⚪"
}
