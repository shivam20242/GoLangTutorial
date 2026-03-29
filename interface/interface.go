package main

import "fmt"

/********interface*********
here interface means
type Animal interface {
   speak()
}

here speak is method that we gonna call


difference between interface and struct was
interface === class in JS
struct === object in JS

STRUCT
type Dog struct {}

func (d Dog) speak() {
   fmt.println("Bark!")
}


INTERFACE
type Animal interface {
 speak()
}


*/

//interface step 1: create a Interface
type Animal interface {
	speak()
}


//structs
type Dog struct {}


func (d Dog) speak() {
	fmt.Println("Bark!")
}

//using interfcae
func MakeSound(a Animal){
	a.speak()
}

func main() {
	d := Dog{}
	MakeSound(d)
}