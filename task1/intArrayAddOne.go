package task1

import (
	"fmt"
	"strconv"
)

/**
给定一个表示 大整数 的整数数组 digits，其中 digits[i] 是整数的第 i 位数字。
这些数字按从左到右，从最高位到最低位排列。这个大整数不包含任何前导 0。
将大整数加 1，并返回结果的数字数组。
*/

func TestIntArrayAddOne() {
	test := []int{1, 2, 3, 4, 9}
	result := intArrayAddOne(test)
	fmt.Println(result)
}

func intArrayAddOne(intArr []int) []int {
	result := make([]int, 0)
	var str string
	for _, v := range intArr {
		str += strconv.Itoa(v)
	}
	dealInt, _ := strconv.Atoi(str)
	dealInt = dealInt + 1
	dealStr := strconv.Itoa(dealInt)
	strChar := []byte(dealStr)
	for i := 0; i < len(strChar); i++ {
		intRs, _ := strconv.Atoi(string(strChar[i]))
		result = append(result[0:], intRs)
	}
	return result
}
