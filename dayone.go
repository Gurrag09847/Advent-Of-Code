package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type DayOne struct {
	nums map[int]int
}

func (d *DayOne) Read_input() []string {
	bytes, err := os.ReadFile("dayone.txt")

	if err != nil {
		log.Fatal(err)
	}

	data := strings.Split(string(bytes), "\n")

	return data
}

func (d *DayOne) MapData(data []string) {
	for _, s := range data {

		if s == "" {
			continue
		}

		num, err := strconv.Atoi(strings.TrimSpace(s))

		if err != nil {
			log.Fatal(err)
		}

		n, ok := d.nums[num]

		if !ok {
			d.nums[num] = 1
		} else {
			d.nums[num] = n + 1
		}
	}
}

func (d *DayOne) GetBottomNums() []int {
	keys := make([]int, 0, len(d.nums))
	for k := range d.nums {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return d.nums[keys[i]] < d.nums[keys[j]]
	})

	if len(keys) > 3 {
		keys = keys[:3]
	}

	return keys[:3]
}

func (d *DayOne) GetTopNums() []int {
	keys := make([]int, 0, len(d.nums))
	for k := range d.nums {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return d.nums[keys[i]] > d.nums[keys[j]]
	})

	if len(keys) > 3 {
		keys = keys[:3]
	}

	return keys[:3]
}

func (d *DayOne) Solve() int {
	data := d.Read_input()
	d.MapData(data)
	top := d.GetTopNums()
	bottom := d.GetBottomNums()
	fmt.Println(bottom[0] * bottom[1] * bottom[2])

	return top[0] * top[1] * top[2]
}
