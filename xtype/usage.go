package xtype

func UsageFromMap[V any](value map[string]V) UsageChecker {
	_ = "STUB: not implemented"
	return *new(UsageChecker)
}

type UsageChecker map[string]struct{}

func (u UsageChecker) Used(key string) { _ = "STUB: not implemented"; return }

func (u UsageChecker) Unused() []string { _ = "STUB: not implemented"; return nil }
