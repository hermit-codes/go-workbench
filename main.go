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
	lessonsCompleted += 2
	lessonsCompleted++
	studyHours := 2.5
	learningActive := true
	var exercisesFailed int
	const separator = "========================================"
	totalLessons := 11
	lessonsRemaining := totalLessons - lessonsCompleted
	lessonsPerSession := 2
	fullSessions := totalLessons / lessonsPerSession
	leftoverLessons := totalLessons % lessonsPerSession
	allLessonsCompleted := lessonsCompleted == totalLessons
	readyForNextSection := allLessonsCompleted && learningActive
	minutesPerLesson := 15
	estimatedRemainingMinutes := (totalLessons - lessonsCompleted) * minutesPerLesson

	fmt.Println(separator)
	fmt.Println("GO SOFTWARE ENGINEERING")
	fmt.Println(separator)
	fmt.Println()
	fmt.Println("Developer:", developer)
	fmt.Println("Specialization:", specialization)
	fmt.Println("Stack:", stack)
	fmt.Println("Objective:", objective)
	fmt.Println("Total Lessons:", totalLessons)
	fmt.Println("Lessons Completed:", lessonsCompleted)
	fmt.Println("Minutes Per Lesson:", minutesPerLesson)
	fmt.Println("Estimated Remaining Minutes:", estimatedRemainingMinutes)
	fmt.Println("Lessons Remaining:", lessonsRemaining)
	fmt.Println("Lessons Per Session:", lessonsPerSession)
	fmt.Println("Full Sessions:", fullSessions)
	fmt.Println("Leftover Lessons:", leftoverLessons)
	fmt.Printf("Study Hours: %.2f\n", studyHours)
	fmt.Println("Learning Active:", learningActive)
	fmt.Println("Exercises Failed:", exercisesFailed)
	fmt.Println("All Lessons Completed:", allLessonsCompleted)
	fmt.Println("Ready For Next Section:", readyForNextSection)
	if lessonsCompleted < 0 || lessonsCompleted > totalLessons {
		fmt.Println("Error: Invalid completed lesson count.")
	} else if lessonsRemaining > 0 {
		fmt.Println("You still have lessons remaining. Keep learning!")
	} else {
		fmt.Println("Congratulations! All lessons completed!")
	}

	if lessonsPerHour := float64(lessonsCompleted) / (studyHours); lessonsPerHour > 0 {
		fmt.Printf("Lessons Per Hour: %.2f\n", lessonsPerHour)
	}

	switch database {
	case "PostgreSQL":
		fmt.Println("Database Type: Client-server relational database")
	case "SQLite":
		fmt.Println("Database Type: Embedded relational database")
	default:
		fmt.Println("Database Type: Unsupported database")
	}
	fmt.Println(separator)
}
