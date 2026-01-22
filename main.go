package main

import "fmt"

// buggyFunction 是一个会触发 panic 的函数
// Bug 1: 访问 nil map
func buggyFunction() {
	var m = make(map[string]int) // nil map，未初始化
	m["key"] = 1                 // 这里会 panic: assignment to entry in nil map
}

// anotherBuggyFunction 访问切片越界
// Bug 2: 数组越界访问
func anotherBuggyFunction() {
	slice := []int{1, 2, 3}
	fmt.Println(slice[10]) // panic: runtime error: index out of range [10] with length 3
}

// nilPointerDereference 空指针解引用
// Bug 3: 空指针解引用
func nilPointerDereference() {
	var ptr *int
	fmt.Println(*ptr) // panic: runtime error: invalid memory address or nil pointer dereference
}

func main() {
	fmt.Println("程序开始运行...")

	// 调用会触发 panic 的函数
	// 取消注释下面任意一行来触发对应的 panic

	buggyFunction() // 触发 nil map panic

	// anotherBuggyFunction() // 触发数组越界 panic

	// nilPointerDereference() // 触发空指针 panic

	fmt.Println("程序正常结束") // 这行永远不会执行
}
