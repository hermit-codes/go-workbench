package main

import "fmt"

func main() {
	var developer string = "hermit-codes"
	var specialization = "Go Backend Development"
	objective := "Become an independent software engineer"
	language := "Go"
	framework := "Gin"
	database := "PostgreSQL"
	stack := language + " + " + framework + " + " + database
	lessonsCompleted := 5

	fmt.Println("========================================")
	fmt.Println("GO SOFTWARE ENGINEERING")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Developer:", developer)
	fmt.Println("Specialization:", specialization)
	fmt.Println("Stack:", stack)
	fmt.Println("Objective:", objective)
	fmt.Println("Lessons Completed:", lessonsCompleted)
	fmt.Println("========================================")
}
