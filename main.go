package main

import "fmt"

func add(a int, b int)int {
	fmt.Println(a+b)
	return a + b
}
func isAdult(age int)bool{
	if age >= 18 {
		return true
	}else {
		return false
	}
}

func isEven(a int, b int)int{
	for a<=b {
		if a%2 == 0 {
			fmt.Println("divisible by 2",a)
		}else if a%3 == 0 {
			fmt.Println("divisible by 3",a)
		}
		a++
	}
	return 0
}

//struct means object
type User struct{
	Name string
}

/*
func update(u *User){
	u.Name = "Updated"
}*/

func changeValue(u User) {
	u.Name = "Value Chnaged"
}

func changePointer(u *User){
	u.Name = "Pointer Changed"
}

//this below for Object/Structs
func main() {
   /*********Create Struct Ways*************
	u1 := User{"Shivam"}
	u2 := &User{"shivam"}
	u := new(User) //Make an empty User box and give me the key of that box and key is u Or we Say pointer.
	//here, what 
	u.Name = "Shivam"

	fmt.Println(&u)//0x2f7163aca060 actual address print
	fmt.Println(u1)
	fmt.Println(&u2)//0x22428b02028 */

	/*******Print Pointer OR Addtress ***********
	u := &User{"Shivam"}
	p := &u

	fmt.Println("Value:", u);
	fmt.Println("Pointer:", p);
	fmt.Println("Pointer Address Points To:", &u)
	*/

	/**************Change Value by pointer********
	user := &User{Name: "Original"}
	fmt.Println("Before Update",user.Name)
	update(user)
	fmt.Println("After update:",user.Name) */

   /*****************Compare Value vs Pointer */
   user := User{"Shivam"}

   changeValue(user)//this won't change value 
   fmt.Println("After changeValue:", user.Name)

   changePointer(&user)
   fmt.Println("After ChangePointer:", user.Name)
}

/*
func main() {
	result := add(3,4)

	fmt.Println("here result declared and used",result)

	var name string = "shivam"
	name = "shiva"
	fmt.Println(name);

	name1 := "sani"

	fmt.Println(name1);

	const finalName string = "shivani";//cannot reassign
	fmt.Println(finalName);
	//finalName = "shiva"

	fmt.Println("this was conditional" , isAdult(18))
	isEven(1,10)

	user := User{"Amit", 22}//here I am creating struct

	

	fmt.Println("here I am using struct",user, user.Name, user.age)

}*/