[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/e2N_DUx5)
# 🧠 Modular Student Evaluation System

## 📋 Assignment Description

In this homework, you will complete a modular student evaluation system using:

- ✅ Interfaces and structs
- ✅ Decorator Pattern
- ✅ Strategy Pattern (for different evaluators)
- ✅ Maps, slices, and basic Go control structures

---

## 🛠 Project Structure

```
homework_2/
├── main.go                    # Entry point
├── models/
│   └── student.go             # Student struct
├── evaluator/
│   ├── evaluator.go           # Evaluator interface
│   ├── weighted.go            # WeightedEvaluator (unimplemented)
│   └── decorators.go          # Two decorators (not implemented) + TODO for one more
├── filters/
│   └── filters.go             # Filtering functions (not implemented)
├── report/
│   └── report.go              # Basic report generator (not implemented)
```

---

## 📚 What You Need to Do

1. ✅ Implement the missing `Evaluate` method in `WeightedEvaluator` so that it satisfies the `Evaluator` interface.
2. ✅ Implement both decorators:
    - `BonusPointsDecorator`
    - `DropLowestGradeDecorator`
3. ✅ Add one more decorator of your own choice in `decorators.go` (e.g., cap grade at 100, round down, etc.).
4. ✅ Implement the filtering logic in `filters.go`:
    - `FilterStudents`
    - `IsFailing`
    - `IsExcellent`
5. ✅ Run `main.go` and make sure it prints:
    - Excellent students
    - Grade report/print for each student

---

## ➕ Bonus Struct: Course

You should add a new struct in `models/course.go`:

```go
type Course struct {
    Code     string
    Title    string
    Students []Student
}
```

### 🧠 Bonus Challenge

Write logic in `main.go` to:
- Create a few `Course` instances with enrolled students
- Apply evaluators within each course
- Print a report for each course (you can reuse `GenerateReport`)

---

## 🧹 Code Quality

Please **install and run a linter** on your code before submission.

We recommend using [`golangci-lint`](https://golangci-lint.run/welcome/install/) (a popular all-in-one Go linter).

### Run
```bash
   golangci-lint run ./...
```

Make sure your code is free of linting errors and warnings before submitting.

---

## 🔎 Notes

- The `main.go` is already complete and will compile once you implement the missing methods.
- Use `panic("not implemented")` as a guide to know what needs to be filled in.

---

Good luck! 🦾