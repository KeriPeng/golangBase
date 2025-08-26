package task1

import (
	"fmt"
)

/*
*
最长公共前缀

考察：字符串处理、循环嵌套

题目：查找字符串数组中的最长公共前缀
*/
func TestGetMaxFrontStr() {
	test := []string{"asdasdasd", "asdd", "asas", "aserer"}
	result := getMaxFrontStr(test)
	fmt.Println(result)
}

func getMaxFrontStr(strArr []string) string {
	var result string
	maxByte := []byte(strArr[0])
	for i := 1; i < len(strArr); i++ {
		nowByte := []byte(strArr[i])
		maxByteLen := len(maxByte)
		nowByteLen := len(nowByte)
		minLen := maxByteLen
		if maxByteLen > nowByteLen {
			minLen = nowByteLen
		}
		for i := 0; i < minLen; i++ {
			if maxByte[i] != nowByte[i] {
				if i == 0 {
					return ""
				}
				maxByte = maxByte[:i]
				break
			}
		}
		if len(maxByte) == 0 {
			break
		}
	}
	result = string(maxByte)
	return result

}
