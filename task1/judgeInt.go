package task1

import (
	"fmt"
	"strconv"
)

/*
*
回文数

考察：数字操作、条件判断
题目：判断一个整数是否是回文数
*/
func TestJudgeInt() {
	test := 12344321
	result := judgeInt(test)
	fmt.Println(result)
}

func judgeInt(num int) bool {
	str := strconv.Itoa(num)
	maxLen := len(str)
	fmt.Println(maxLen)
	fmt.Println(maxLen / 2)
	for i := 0; i < maxLen/2; i++ {
		if str[i] != str[maxLen-i-1] {
			return false
		}
	}
	return true
}
