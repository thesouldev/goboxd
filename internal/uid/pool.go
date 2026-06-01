package uid

import "sync/atomic"

var counter atomic.Int64

func Next() (uid int, gid int) {
	n := int(counter.Add(1) % 100_000)
	return 100_000 + n, 100_000 + n
}
