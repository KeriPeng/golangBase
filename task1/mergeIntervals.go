package task1

import (
	"fmt"
	"sort"
)

/*
*56. 合并区间：以数组 intervals 表示若干个区间的集合，其中单个区间为
intervals[i] = [starti, endi] 。请你合并所有重叠的区间，并返回一个不重叠的区间数组，
该数组需恰好覆盖输入中的所有区间。可以先对区间数组按照区间的起始位置进行排序，
然后使用一个切片来存储合并后的区间，遍历排序后的区间数组，将当前区间与切片中最后一个区间进行比较，
如果有重叠，则合并区间；如果没有重叠，则将当前区间添加到切片中。
*/
func TestMergeIntervals() {
	test := []Interval{{1, 5}, {2, 6}, {5, 10}, {15, 18}}
	result := mergeIntervals(test)
	fmt.Println(result)
}

type Interval struct {
	Start int
	End   int
}

func mergeIntervals(intervals []Interval) []Interval {
	if len(intervals) <= 1 {
		return intervals
	}

	// 排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i].Start < intervals[j].Start
	})

	result := []Interval{intervals[0]}

	for i := 1; i < len(intervals); i++ {
		last := &result[len(result)-1]
		current := intervals[i]

		if current.Start <= last.End {
			// 合并区间
			last.End = max(last.End, current.End)
		} else {
			// 添加新区间
			result = append(result, current)
		}
	}

	return result
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
