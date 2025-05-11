package evaluator

import "homework_2/models"

type Evaluator interface {
	Evaluate(s models.Student) (float64, error)
}
