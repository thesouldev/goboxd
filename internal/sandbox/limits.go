package sandbox

const kbPerMiB = 1024
const msPerSecond = 1000

// Limits contains the resource settings passed to nsjail.
type Limits struct {
	WallTimeMS   int
	MemoryKB     int
	MaxProcesses int
}

// WallTimeSeconds returns the ceiling second value expected by nsjail.
func (l Limits) WallTimeSeconds() int {
	return ceilPositive(l.WallTimeMS, msPerSecond)
}

// MemoryMiB returns the ceiling MiB value expected by nsjail rlimit_as.
func (l Limits) MemoryMiB() int {
	return ceilPositive(l.MemoryKB, kbPerMiB)
}

func ceilPositive(value, unit int) int {
	if value <= 0 {
		return 0
	}

	return (value + unit - 1) / unit
}
