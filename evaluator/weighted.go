package evaluator

import (
	"errors"
	"homework_2/models"
)

type WeightedEvaluator struct{}

func (w WeightedEvaluator) Evaluate(s models.Student) (float64, error) {
	if len(s.Grades) == 0 {
		return 0, errors.New("no grades available")
	}

	total := 0
	for _, grade := range s.Grades {
		total += grade
	}

	return float64(total) / float64(len(s.Grades)), nil
}
