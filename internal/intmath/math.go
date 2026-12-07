package intmath

func Abs(x int) uint64 {
	if x >= 0 {
		return uint64(x)
	}
	return uint64(x * -1)
}
