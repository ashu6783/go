package main

import (
	"fmt"
	// "time"
)

func main() {
	// simple switch

	// i := 5

	// switch i {
	// case 1:
	// 	fmt.Println("one");
	// case 2:
	// 	fmt.Println("two");
	// default:
	// 	fmt.Println("other");
	// }


	// multiple condition switch

	// switch time.Now().Weekday(){
	// case time.Saturday , time.Sunday:
	// 	fmt.Println("It's Weekend")
	// default:
	// 	fmt.Println("it's workday")
	// }


	// type switch

	whoAmI:=func(i interface{}){
		switch t:= i.(type){
		case int:
			fmt.Println("it's an integer")
		case bool:
			fmt.Println("It's boolean")
		default:
			fmt.Println("other",t)
		}

	}
	whoAmI(4);
}