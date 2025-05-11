package main

import (
	"fmt"
	"homework_2/evaluator"
	"homework_2/filters"
	"homework_2/models"
	"homework_2/report"
)

func main() {
	students := []models.Student{
		{ID: 1, Name: "Kemal", Grades: []int{90, 85, 88}},
		{ID: 2, Name: "Aliya", Grades: []int{60, 70, 65}},
		{ID: 3, Name: "Zara", Grades: []int{100, 100, 95}},
	}

	var eval evaluator.Evaluator = evaluator.WeightedEvaluator{}
	eval = evaluator.BonusPointsDecorator{Evaluator: eval}
	eval = evaluator.DropLowestGradeDecorator{Evaluator: eval}

	excellent := filters.FilterStudents(students, filters.IsExcellent(eval))
	fmt.Println("Excellent students:")
	for _, s := range excellent {
		fmt.Println("-", s.Name)
	}

	fmt.Println("\nReport:")
	fmt.Println(report.GenerateReport(students, eval))
}
