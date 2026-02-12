package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// struct
type gasEngine struct {
	mpg       uint8
	gallons   uint8 //NB default value is 0 each
	ownerInfo owner
}
type owner struct {
	name string
}

type Task struct {
	useremail  string
	typeofUser string
}

func main() {
	/*Variables in go*/
	var intNum int = 32767
	intNum = intNum + 1
	fmt.Println(intNum)

	var floatNum float32 = 12345678.9
	fmt.Println(floatNum)

	/*You cannot perform operation with 2 different varaible tyoes*/
	var floatNum32 float32 = 10.1
	var intNum32 int32 = 3
	var result float32 = floatNum32 + float32(intNum32)
	fmt.Println(result)

	//getting length of a string
	fmt.Println(utf8.RuneCountInString("Paul"))

	// rune representing single characters
	var name rune = 'a'
	fmt.Println(name)

	// boolean
	boolValue := true // equivilent to var bollValue bool = true;
	fmt.Println(boolValue)

	var1, var2 := 1, 2
	fmt.Println(var1, var2)

	//if you want to code to remain the way it is use const
	const cannotChange string = "Cannot be changed"
	const myName string = "My Name"
	const numerator = 100
	const denominator = 100
	fmt.Println(cannotChange)

	/*functions in go*/
	printMe(myName)

	var result1, remainder, err = performDivision(numerator, denominator)
	if err != nil {
		fmt.Printf(err.Error())
	}
	fmt.Println(result1)
	fmt.Println(remainder)

	// arrays
	myArrays()

	//slice
	slice()

	//maps
	myMaps()

	//loops
	myLoops()

	//strings
	myString()

	// structs
	myStructs()

	//pointers
	pointers()

	// goroutunes
	goRoutines()
}

func printMe(name string) {
	fmt.Println("printMe", name)
}

func performDivision(numerator int, denominator int) (int, int, error) {
	var err error //default is nil
	if denominator == 0 {
		err = errors.New("Cannot divide by zero! Please try again")
	}
	diviResult := numerator / denominator
	diviremainder := numerator % denominator
	return diviResult, diviremainder, err
}

func myArrays() {
	var array1 [3]int32 = [3]int32{1, 2, 3}
	array2 := array1
	array3 := [...]bool{false, true, false, true}
	fmt.Printf("array3: %v, array2: %v\n", array3, array2)
	fmt.Printf("array2 taken from array1: %v\n", array2)
	fmt.Println(array1)
	fmt.Println(array1[1:3]) // second and thrid element

	//print mememory allocation
	fmt.Println(&array1[0])
	fmt.Println(&array1[1])
	fmt.Println(&array1[2])

}

func slice() {
	mySlice := []int{1, 2, 3}
	//var mySlice2 []int32 = []int32{1, 2, 3}
	mySlice = append(mySlice, 4)
	fmt.Printf("mySlice after adding 4: %v\n", mySlice)

	//adding multipl element to slice
	multiSLice := []int32{1, 2, 3}
	mySlice = append(mySlice, mySlice...)
	fmt.Print(multiSLice)

	// another way to create to slice is using the make operatpr
	var intslice []int32 = make([]int32, 3, len(mySlice))
	fmt.Printf("make slice: %v\n", intslice)
}

func myMaps() {
	var mymap map[string]uint8 = make(map[string]uint8)
	mymap = map[string]uint8{"Adam": 12, "Paul": 34}
	delete(mymap, "Adam") // dleted by refrence
	fmt.Println(mymap)

	mymap2 := map[string]uint8{"a": 1, "b": 2}
	var num, ok = mymap2["t"]
	if ok {
		fmt.Printf("mymap2[\"a\"]: %v\n", num)
	} else {
		fmt.Printf("Oops! Invalid key.")
	}
}

func myLoops() {
	myNum := 0

	//map
	var nameAndAge map[string]uint8 = map[string]uint8{
		"Adame": 12,
		"Paul":  34,
		"Peter": 12,
	}
	//array
	var ageAndNuber [3]int32 = [3]int32{1, 2, 3}
	fmt.Printf("nameAndAge: %v\n", nameAndAge)

	//slide
	var mySLide1 []int32 = []int32{1, 2, 3}
	fmt.Printf("mySLide1: %v\n", mySLide1)

	//looping over maps
	for name := range nameAndAge {
		fmt.Printf("Name of persons: %v\n", name)
	}

	//looping over arrays
	for index, age := range ageAndNuber {
		fmt.Printf("Age: %v\n Index: %d", index, age)
	}

	//looping over slides
	for i, v := range mySLide1 {
		fmt.Printf("mySLide1[%d]: %v\n", i, v)
	}

	// the below loop can be refer to while loop
	//for myNum < 10 {
	//	fmt.Printf("myNum: %v\n", myNum)
	//	myNum++
	//}

	//Printing i love you babe 1000
	for myNum < 1000 {
		fmt.Printf("(%v) I Love you Babe!\n", myNum+1)
		myNum++
	}

}

func myString() {
	var stringS = []string{"C", "a", "m", "e", "r", "o", "o", "n"}
	var strBuilder strings.Builder

	for i := range stringS {
		strBuilder.WriteString(stringS[i])
	}
	var catStr = strBuilder.String()
	fmt.Println("The word combine is: ", catStr)
}

func myStructs() {
	var myEngine gasEngine = gasEngine{1, 1, owner{"Mike"}}
	fmt.Printf("myEngine type: %T\n", myEngine)
	fmt.Println(myEngine.mpg, myEngine.gallons, myEngine.ownerInfo.name)
}

func pointers() {
	var p *int32 = new(int32) // store memory address of int32 value, ie 0
	var i int32
	fmt.Printf("The value p points to is %v\n", *p)
	fmt.Printf("The value i location is %v\n", &i)
	//*p = 10
	p = &i // stores the memory address of i
	*p = 1
	fmt.Printf("The value p points to is %v\n", *p)
	fmt.Printf("The value i points to is %v\n", i)
}

func goRoutines() {
	// 1. Create a Channel (the conveyor belt)
	// Using a buffer of 10 so we can hold jobs even if workers are busy.
	jobQueue := make(chan Task, 10)

	// 2. Start Goroutines (the workers)
	// We start 3 workers that will run forever in the background.
	for w := 1; w <= 3; w++ {
		go workers(w, jobQueue)
	}

	// 3. Scenario: 5 users sign up at once
	users := []string{"alex@example.com", "bea@example.com", "cory@example.com", "dan@example.com", "eve@example.com"}

	for _, email := range users {
		fmt.Printf("--> Saving %s to Database...\n", email)

		// Send tasks to the background workers via the channel
		jobQueue <- Task{useremail: email, typeofUser: "Welcome Email"}
		jobQueue <- Task{useremail: email, typeofUser: "Analytics Update"}
	}

	// Wait a bit to see the workers finish before the program ends
	time.Sleep(time.Second * 10)
}

func workers(id int, job <-chan Task) {
	for task := range job {
		fmt.Printf("Worker %d starting %s for %s\n", id, task.typeofUser, task.useremail)
		time.Sleep(time.Second * 2) // could call email service to send email
		fmt.Printf("Worker %d finished %s\n", id, task.typeofUser)
	}
}
