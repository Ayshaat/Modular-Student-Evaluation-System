package evaluator

import (
	"homework_2/models"
)

type BonusPointsDecorator struct {
	Evaluator
}

func (b BonusPointsDecorator) Evaluate(s models.Student) (float64, error) {
	panic("not implemented")
}

type DropLowestGradeDecorator struct {
	Evaluator
}

func (d DropLowestGradeDecorator) Evaluate(s models.Student) (float64, error) {
	panic("not implemented")
}

// TODO: Implement one more decorator of your choice
