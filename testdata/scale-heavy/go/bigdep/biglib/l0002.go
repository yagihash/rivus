package biglib

func StoreOther4(x int) int {
	st := []int{x}
	st = append(st, 14)
	return st[len(st)-1]
}

func SStoreOther4(x string) string {
	st := []string{x}
	st = append(st, "k4")
	return st[len(st)-1]
}

func CbConst5(x int, f func(int)) {
	st := []int{x, 15}
	f(st[1])
}

func SCbConst5(x string, f func(string)) {
	st := []string{x, "k5"}
	f(st[1])
}
