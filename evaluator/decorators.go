package evaluator

import (
	"homework_2/constants"
	"homework_2/models"
)

type BonusPointsDecorator struct {
	Evaluator
}

func (b BonusPointsDecorator) Evaluate(s models.Student) (float64, error) {
	score, err := b.Evaluator.Evaluate(s)
	if err != nil {
		return 0, err
	}

	return score + constants.BonusPoints, nil
}

type DropLowestGradeDecorator struct {
	Evaluator
}

func (d DropLowestGradeDecorator) Evaluate(s models.Student) (float64, error) {
	if len(s.Grades) <= 1 {
		return d.Evaluator.Evaluate(s)
	}

	minIndex := 0
	for i, grade := range s.Grades {
		if grade < s.Grades[minIndex] {
			minIndex = i
		}
	}

	newGrades := append(s.Grades[:minIndex], s.Grades[minIndex+1:]...)
	newStudent := models.Student{
		ID:     s.ID,
		Name:   s.Name,
		Grades: newGrades,
	}

	return d.Evaluator.Evaluate(newStudent)
}

type MinimumScoreDecorator struct {
	Evaluator
	MinScore float64
}

func (m MinimumScoreDecorator) Evaluate(s models.Student) (float64, error) {
	score, err := m.Evaluator.Evaluate(s)
	if err != nil {
		return 0, err
	}

	if score < m.MinScore {
		return m.MinScore, nil
	}

	return score, nil
}
