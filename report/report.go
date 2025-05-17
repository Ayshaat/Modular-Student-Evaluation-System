package report

import (
	"fmt"
	"homework_2/evaluator"
	"homework_2/models"
)

func GenerateReport(students []models.Student, e evaluator.Evaluator) string {
	report := ""

	for _, s := range students {
		score, err := e.Evaluate(s)
		if err != nil {
			report += fmt.Sprintf("%s: Error evaluating\n", s.Name)
		} else {
			report += fmt.Sprintf("%s: %.2f\n", s.Name, score)
		}
	}

	return report
}
