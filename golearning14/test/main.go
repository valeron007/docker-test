package test

const (
	DaysInWeekCount = 7
)

func Sum(x, y int) int {
	return x + y
}

func GetWeeksCount(daysCount int) int {
	return DaysInWeekCount * daysCount
}
