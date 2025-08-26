package task1

import "fmt"

/**
字符串
有效的括号

考察：字符串处理、栈的使用

题目：给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串，判断字符串是否有效
*/

func TestJudgeBracket() {
	test := "[[{()}}]]"
	result := judgeBracket(test)
	fmt.Println(result)
}

func judgeBracket(str string) bool {
	result := true
	var strArr []string

	for _, char := range str {
		strArr = append(strArr, string(char))
	}
	fmt.Println(strArr)
	var dealSlice []string
	for i := 0; i < len(strArr); i++ {
		fmt.Println("slice-------", dealSlice)
		var maxLenSlice = len(dealSlice)
		if maxLenSlice == 0 {
			dealSlice = append(dealSlice, strArr[i])
			continue
		}
		var lastStr = dealSlice[maxLenSlice-1]
		var matchBra = getMatchBracket(strArr[i])
		if lastStr == matchBra {
			fmt.Println("before", dealSlice)
			dealSlice = dealSlice[:maxLenSlice-1]
			fmt.Println("after", dealSlice)
		} else {
			fmt.Println("no before", dealSlice)
			dealSlice = append(dealSlice, strArr[i])
			fmt.Println("no after", dealSlice)
		}
	}
	if len(dealSlice) != 0 {
		result = false
	}
	return result
}

func getMatchBracket(str string) string {
	var result string
	switch str {
	case ")":
		result = "("
	case "]":
		result = "["
	case "}":
		result = "{"
	default:
		result = "0"
	}
	return result
}
