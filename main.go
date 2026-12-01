package main

import (
	"github.com/goforj/godump"
)

func main() {
	dayOne := &DayOne{
		nums: map[int]int{},
	}

	godump.Dump(dayOne.Solve())
}
