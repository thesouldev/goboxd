package sandbox

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// AvailableMemory returns the container's memory limit, or the total memory of
// the host if no limit is set.
func AvailableMemory() (int64, error) {
	if limit, err := cgroup(cgroupRoot).read("memory.max", ""); err == nil {
		return limit, nil
	}
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, err
	}
	for line := range strings.Lines(string(data)) {
		if fields := strings.Fields(line); len(fields) == 3 && fields[0] == "MemTotal:" {
			kilobytes, err := strconv.ParseInt(fields[1], 10, 64)
			return kilobytes << 10, err
		}
	}
	return 0, fmt.Errorf("/proc/meminfo has no MemTotal")
}
