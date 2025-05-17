package main

import (
	"fmt"
	"homework_2/constants"
	"homework_2/evaluator"
	"homework_2/filters"
	"homework_2/models"
	"homework_2/report"
)

func main() {
	students := []models.Student{
		{ID: 1, Name: "Kemal", Grades: []int{90, 85, 88}},
		{ID: constants.MinStudentIDAliya, Name: "Aliya", Grades: []int{60, 70, 65}},
		{ID: constants.MinStudentIDZara, Name: "Zara", Grades: []int{100, 100, 95}},
		{ID: constants.MinStudentIDJack, Name: "Jack", Grades: []int{30, 40, 50}}, //low grade example
	}

	var eval evaluator.Evaluator = evaluator.WeightedEvaluator{}
	eval = evaluator.BonusPointsDecorator{Evaluator: eval}
	eval = evaluator.DropLowestGradeDecorator{Evaluator: eval}
	eval = evaluator.MinimumScoreDecorator{Evaluator: eval, MinScore: constants.MinimumScoreThreshold}

	excellent := filters.FilterStudents(students, filters.IsExcellent(eval))

	fmt.Println("Excellent students:")

	for _, s := range excellent {
		fmt.Println("-", s.Name)
	}

	fmt.Println("\nReport:")
	fmt.Println(report.GenerateReport(students, eval))

	courses := []models.Course{
		{
			Code:     "CS101",
			Title:    "Design and Analysis of Algorithm",
			Students: students,
		},
		{
			Code:  "MATH201",
			Title: "Linear Algebra",
			Students: []models.Student{
				{ID: constants.StudentIDFatma, Name: "Fatma", Grades: []int{75, 80, 77}},
				{ID: constants.StudentIDOmar, Name: "Omar", Grades: []int{45, 55, 73}},
			},
		},
	}

	fmt.Println("\nCourse Reports:")

	for _, course := range courses {
		fmt.Printf("\n%s - %s\n", course.Code, course.Title)
		fmt.Print(report.GenerateReport(course.Students, eval))
	}

	failing := filters.FilterStudents(students, filters.IsFailing(eval))

	fmt.Println("\nFailing students: ")

	for _, s := range failing {
		fmt.Println("-", s.Name)
	}
}
