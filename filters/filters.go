package filters

import (
	"homework_2/constants"
	"homework_2/evaluator"
	"homework_2/models"
)

type StudentFilter func(models.Student) bool

func FilterStudents(students []models.Student, filter StudentFilter) []models.Student {
	var result []models.Student

	for _, s := range students {
		if filter(s) {
			result = append(result, s)
		}
	}

	return result
}
func IsFailing(e evaluator.Evaluator) StudentFilter {
	return func(s models.Student) bool {
		score, err := e.Evaluate(s)
		if err != nil {
			return false
		}

		return score < constants.PassingScore
	}
}
func IsExcellent(e evaluator.Evaluator) StudentFilter {
	return func(s models.Student) bool {
		score, err := e.Evaluate(s)
		if err != nil {
			return false
		}

		return score >= constants.ExcellentScore
	}
}
