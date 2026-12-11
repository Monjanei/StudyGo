package main

import "fmt"

func f1() int {
	x := 5
	defer func() {
		x++
	}()
	return x
}

func f2() (x int) {
	defer func() {
		x++
	}()
	return 5
}

func f3() (y int) {
	x := 5
	defer func() {
		x++
	}()
	return x
}
func f4() (x int) {
	defer func(x int) {
		x++
	}(x)
	return 5
}
func e12(x int) (r int) {
	defer func() {
		x = x + 10 // 捕获外层形参 x
		r = x      // 改具名返回值
	}()
	return x
}
func e11(x int) int {
	defer func(x int) {
		x = x + 10
	}(x)
	return x
}
func a() (x int) {
	x = 3
	defer func(x int) {
		x = x * 10
	}(x)
	return x
}
func b() int {
	x := 3
	defer func() {
		x = x * 10
	}()
	return x
}
func c() (x int) {
	x = 1
	defer func() {
		x = x + 100
	}()
	defer func() {
		x = x * 2
	}()
	return x
}
func main() {
	fmt.Println("f1:", f1())
	fmt.Println("f2:", f2())
	fmt.Println("f3:", f3())
	fmt.Println("f4:", f4())
	fmt.Println("e12:", e12(1))
	fmt.Println("e11:", e11(1))
	fmt.Println("a：", a())
	fmt.Println("b：", b())
	fmt.Println("c：", c())
}
