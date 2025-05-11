package filters

import (
	"homework_2/evaluator"
	"homework_2/models"
)

type StudentFilter func(models.Student) bool

func FilterStudents(students []models.Student, filter StudentFilter) []models.Student {
	panic("not implemented")
}

func IsFailing(e evaluator.Evaluator) StudentFilter {
	return func(s models.Student) bool {
		panic("not implemented")
	}
}

func IsExcellent(e evaluator.Evaluator) StudentFilter {
	return func(s models.Student) bool {
		panic("not implemented")

	}
}
