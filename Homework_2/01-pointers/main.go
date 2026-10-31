package main

import "fmt"

// go всегда создает копии, поэтому указываем & и *,
// чтобы менять саму переменную по адресу

func Increment(value *int) {
	// TODO: увеличьте число по указателю и обработайте nil.
	if value == nil {
		//fmt.Println("nil pointer")
		return
	} else {
		*value++
	}
}

func main() {
	number := 10
	Increment(&number)
	fmt.Println(number) // 11

	Increment(&number)
	fmt.Println(number) // 12

	Increment(nil) // программа продолжает работать
}
