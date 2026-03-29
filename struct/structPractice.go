package main

import "fmt"

type Car struct {
	Name string
	Speed int
}

func updateCar(c *Car){
	c.Name = "Audi"
	c.Speed = 200
	return c.Name, c.Speed
}

func main(){
	car := &Car{Name:"BMW", Speed: 150}

	fmt.Println(car.Name, car.Speed)
}