package main

import "fmt"

func main() {
	/* Values: */
	fmt.Println("Hello, World!")      //Hello, World!
	fmt.Println("go" + "lang")        //golang
	fmt.Println("1+1 =", 1+1)         //1+1 = 2
	fmt.Println("7.0/3.0 =", 7.0/3.0) //7.0/3.0 = 2.3333333333333335
	fmt.Println(true && false)        //false
	fmt.Println(true || false)        //true
	fmt.Println(!true)                //false

	/* Variables */
	var a = "initial"
	fmt.Println(a)

	//You can declare multiple variables at once.
	//Go will infer the type of initialized variables.
	var b, c int = 1, 2
	fmt.Println(b, c) //-> 1 2
	var d = true
	fmt.Println(d)

	//Variables declared without a corresponding initialization are zero-valued.
	// For example, the zero value for an int is 0.
	var e int
	fmt.Println(e) //0

	//The := syntax is shorthand for declaring and initializing a variable, e.g. for var f string = "apple" in this case.
	// This syntax is only available inside functions. It uses type inference

	f := "apple"
	fmt.Println(f)

	/* Primitive types are */

	/*
	   bool

	   string

	   int  int8  int16  int32  int64
	   uint uint8 uint16 uint32 uint64 uintptr

	   byte // alias for uint8

	   rune // alias for int32
	        // represents a Unicode code point

	   float32 float64

	   complex64 complex128
	*/

}
