// Assignment 02 — Go Variables
//
// QUESTION:
// Create a Go program and complete these tasks:
//
// 1. Declare a string variable without a value, then assign "Vansh" later.
// 2. Declare city using var with type inference and value "Jind".
// 3. Declare country with an explicit type and value "India".
// 4. Declare age and year together as int variables without values, then assign 22 and 2026.
// 5. Declare and initialize two int variables together with values 10 and 20.
// 6. Declare two variables of different types together with values 95 and "Passed".
// 7. Create a grouped var (...) declaration containing:
//    - one int without a value, then assign 50
//    - one variable with inferred type and value "Hello Go"
//    - one int with explicit type and value 100
//    - two different-type variables initialized together with 3 and "Active"
//    - two string variables without values, then assign "Backend" and "Developer"
// 8. Declare nickname using := with value "Vanshu".
// 9. Declare two different-type variables together using := with values 1 and "Go".
//
// Print every variable with its label and value in this exact format:
//
// EXPECTED OUTPUT:
// Name: Vansh
// City: Jind
// Country: India
// Age: 22
// Year: 2026
// First: 10
// Second: 20
// Score: 95
// Status: Passed
// Group Int: 50
// Group Message: Hello Go
// Group Explicit: 100
// Group Count: 3
// Group Status: Active
// Group String 1: Backend
// Group String 2: Developer
// Nickname: Vanshu
// Code: 1
// Language: Go
//
// RULES:
// - Use only concepts from Page 2: var, grouped declarations, type inference,
//   assignments, and :=.
// - Do not use const, loops, conditions, or extra functions.
// - Use fmt.Println().
// - Run: go run assignment-02.go
//
// ANSWER (correct solution):

package main

import "fmt"

func main() {
	var name string
	var city = "Jind"
	var country string = "India"
	var age, year int
	var first, second int = 10, 20
	var score, status = 95, "Passed"

	var (
		x              int
		group_message  = "Hello Go"
		group_explicit int = 100
		dif1, dif2        = 3, "Active"
		bd1, bd2      string
	)

	nickname := "Vanshu"
	diff1, diff2 := 1, "Go"

	name = "Vansh"
	age = 22
	year = 2026
	x = 50
	bd1 = "Backend"
	bd2 = "Developer"

	fmt.Println("Name:", name)
	fmt.Println("City:", city)
	fmt.Println("Country:", country)
	fmt.Println("Age:", age)
	fmt.Println("Year:", year)
	fmt.Println("First:", first)
	fmt.Println("Second:", second)
	fmt.Println("Score:", score)
	fmt.Println("Status:", status)
	fmt.Println("Group Int:", x)
	fmt.Println("Group Message:", group_message)
	fmt.Println("Group Explicit:", group_explicit)
	fmt.Println("Group Count:", dif1)
	fmt.Println("Group Status:", dif2)
	fmt.Println("Group String 1:", bd1)
	fmt.Println("Group String 2:", bd2)
	fmt.Println("Nickname:", nickname)
	fmt.Println("Code:", diff1)
	fmt.Println("Language:", diff2)
}
