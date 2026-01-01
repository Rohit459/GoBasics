// package main

// import (
// 	"fmt"

// 	"github.com/gofiber/fiber/v2"
// )

// // functions
// func getUserById(id int) (string, int) {
// 	// dummy function to simulate fetching user by ID
// 	return "John Doe", id
// }

// func calculateSum(numbers ...int) int {
// 	sum := 0
// 	for _, number := range numbers {
// 		sum += number
// 	}
// 	return sum
// }

// func userFullName(firstName string, lastName string) string {
// 	return firstName + " " + lastName
// }

// // receiver function example
// type Circle struct {
// 	radius float64
// }

// func (c Circle) area() float64 {
// 	return 3.14 * c.radius * c.radius
// }

// // entry point
// func main() {
// 	fmt.Println("I am in the main function.")
// 	app := fiber.New()
// 	MyHelperFunction()

// 	// variables
// 	var age int
// 	var name string
// 	var height float64
// 	var isEmployed bool

// 	age = 34
// 	name = "John Doe"
// 	height = 5.9
// 	isEmployed = true

// 	fmt.Println("Name:", name)
// 	fmt.Println("Age:", age)
// 	fmt.Println("Height:", height)
// 	fmt.Println("Employed:", isEmployed)

// 	// arrays and slices
// 	var myFamily [2]string
// 	myFamily[0] = "Rohit"
// 	myFamily[1] = "Vanaja"

// 	myFriends := [2]string{"M", "V"}

// 	// slices - dynamically growing arrays
// 	var myTechStack []string
// 	myTechStack = append(myTechStack, "Go")
// 	myTechStack = append(myTechStack, "Docker", "K8S")

// 	// multidimensional arrays
// 	myCurrencies := [2][2]string{
// 		{"USD", "Dollar"},
// 		{"INR", "Rupee"},
// 	}

// 	//multideminsional slices
// 	myLanguages := [][]string{
// 		{"Go", "Python", "JavaScript"},
// 		{"Spanish", "French", "German"},
// 	}

// 	fmt.Printf("my family is %v \n", myFamily)
// 	fmt.Printf("my friends are %v \n", myFriends)
// 	fmt.Printf("my tech stack is %v \n", myTechStack)
// 	fmt.Printf("my currencies are %v \n", myCurrencies)
// 	fmt.Printf("my languages are %v \n", myLanguages)

// 	// map - key value pairs
// 	myDetails := make(map[string]string)
// 	myDetails["name"] = "John Doe"
// 	myDetails["occupation"] = "Software Developer"
// 	myDetails["country"] = "USA"

// 	fmt.Printf("my details are %v \n", myDetails)

// 	// delete a key from map
// 	delete(myDetails, "country")
// 	fmt.Printf("my details after deletion are %v \n", myDetails)

// 	// structs
// 	type ProductDetails struct {
// 		description string
// 		rating      float64
// 	}

// 	type Product struct {
// 		Name  string `json:"product_name"`
// 		Price float64
// 		Stock int
// 		ProductDetails
// 	}

// 	var product1 Product
// 	product1 = Product{
// 		Name:  "Laptop",
// 		Price: 999.99,
// 		Stock: 10,
// 		ProductDetails: ProductDetails{
// 			description: "A high-performance laptop",
// 			rating:      4.5,
// 		},
// 	}

// 	fmt.Printf("product details are %v \n", product1)

// 	product1.Name = "Gaming Laptop"
// 	fmt.Printf("updated product details are %v \n", product1)

// 	//Conditionals
// 	/*
// 		if else statements
// 		switch cases
// 		select statements
// 	*/

// 	personAge := 30
// 	if personAge > 65 {
// 		fmt.Println("You are a senior citizen.")
// 	} else if personAge >= 18 {
// 		fmt.Println("You are an adult.")
// 	} else {
// 		fmt.Println("You are a minor.")
// 	}

// 	seatClass := "Business"
// 	switch seatClass {
// 	case "Economy":
// 		fmt.Println("You have selected Economy class.")
// 	case "Business":
// 		fmt.Println("You have selected Business class.")
// 	case "First":
// 		fmt.Println("You have selected First class.")
// 	default:
// 		fmt.Println("Invalid seat class selected.")
// 	}

// 	// loops
// 	for i := 1; i <= 5; i++ {
// 		fmt.Printf("Iteration %d\n", i)
// 	}

// 	var bikes []string = []string{"Triumph", "Honda", "BMW"}
// 	for index, bike := range bikes {
// 		fmt.Printf("Bike %d: %s\n", index+1, bike)
// 	}

// 	finishLoop := 0

// 	for {
// 		fmt.Printf("Inside finite loop, %d\n", finishLoop)
// 		finishLoop++
// 		if finishLoop >= 3 {
// 			break
// 		}
// 	}

// 	// Pointers
// 	myLaptop := "Dell XPS 15"
// 	var laptopPointer *string
// 	laptopPointer = &myLaptop
// 	fmt.Printf("Laptop name is %s \n", *laptopPointer)

// 	// functions
// 	userName, userID := getUserById(101)
// 	fmt.Printf("User Name: %s, User ID: %d\n", userName, userID)

// 	// receiver function invocation
// 	myCircle := Circle{radius: 5}
// 	myCircle.area()
// 	fmt.Printf("Area of the circle is %f \n", myCircle.area())

// 	app.Listen("localhost:9000")
// }
