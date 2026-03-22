package main

import (
	"fmt"
)

func main(){
	result:= add(1,2)
fmt.Println(result)

}

// func printSomething(value interface{}){
// 	intVal, ok := value.(int)
// 	if ok {
// 			fmt.Println("integer:", intVal)
// 			return
// 	}
// 	floatVal, ok := value.(float64)
// 	if ok {
// 			fmt.Println("float:", floatVal)
// 			return
// 	}
// 	stringVal, ok := value.(string)
// 	if ok {
// 			fmt.Println("string:", stringVal)
// 			return
// 	}
// 	// switch value.(type){
// 	// case int:
// 	// 	fmt.Println("integer:", value)
// 	// case float64:
// 	// 	fmt.Println("float64", value)
// 	// case string:
// 	// 	fmt.Println(value)
// 	// default:
// 	// }
// }

// atau bisa juga untuk hasil yang lebih spesifik
// func add(a, b interface{}) interface{} {
// aInt, aIsInt := a.(int)
// bInt, bIsInt := b.(int)
// if aIsInt && bIsInt {
// 	return aInt + bInt
// }
// aFloat, aIsFloat := a.(float64)
// bFloat, bIsFloat := b.(float64)
// if aIsFloat && bIsFloat {
// 	return aFloat + bFloat
// }
// aString, aIsString := a.(string)
// bString, bIsString := b.(string)
// if aIsString && bIsString {
// 	return aString + bString
// }
// return  nil
// }

// atau dengan yang paling baik menggunkan generic

func add[T int|float64|string](a, b T) T{
return a + b
}