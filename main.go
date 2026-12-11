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
	studyHours := 2.5
	learningActive := true
	var exercisesFailed int

	fmt.Println("========================================")
	fmt.Println("GO SOFTWARE ENGINEERING")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Developer:", developer)
	fmt.Println("Specialization:", specialization)
	fmt.Println("Stack:", stack)
	fmt.Println("Objective:", objective)
	fmt.Println("Lessons Completed:", lessonsCompleted)
	fmt.Println("Study Hours:", studyHours)
	fmt.Println("Learning Active:", learningActive)
	fmt.Println("Exercises Failed:", exercisesFailed)
	fmt.Println("========================================")
}
