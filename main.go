package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

/*
type Person struct {
	Name string
	Age  int
}*/

func main() {
	circle := Circle{Radius: 10}

	var shape Shape = circle

	fmt.Println(shape.Area())
	/*
		fmt.Println("Hello world!")

		var variableX, varY, varZ = 4, 0, "0"
		fmt.Println(variableX + varY)
		fmt.Println(varZ)

		{
			xx := 22
			fmt.Println(xx)
		}
		var array [3]int = [3]int{1, 2, 3}
		fmt.Println(array)

		var originVar int = 42
		var pointerVar *int = &originVar
		fmt.Println(*pointerVar)

		var human Person = Person{Name: "Adli", Age: 22}
		fmt.Println(human)

		var myMap map[string]int = map[string]int{"three": 3, "two": 2, "one": 1}
		fmt.Println(myMap)
	*/

}
