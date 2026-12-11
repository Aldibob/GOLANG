package main

import (
	"fmt"
	shape "github/Aldi/GOLANG/shapes"
)

func main() {
	var shapes [4]shape.Shape = [4]shape.Shape{
		shape.Rectangle{Width: 10, Height: 5},
		shape.Circle{Radius: 5},
		shape.Square{Side: 4},
		shape.Triangle{SideA: 4, SideB: 5, SideC: 6},
	}

	for _, shape := range shapes {
		fmt.Printf("%T area: %.2f\n", shape, shape.Area())
		fmt.Printf("%T perimeter: %.2f\n", shape, shape.Perimeter())
	}

}
