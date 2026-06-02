package grades

func init() {
	students = []Student{
		{
			ID:        1,
			FirstName: "John",
			LastName:  "Doe",
			Grades: []Grade{
				{Title: "Quiz 1", Type: GradeQuiz, Score: 85.0},
				{Title: "Test 1", Type: GradeTest, Score: 90.0},
				{Title: "Exam 1", Type: GradeExam, Score: 92.0},
			},
		},
		{
			ID:        2,
			FirstName: "Jane",
			LastName:  "Smith",
			Grades: []Grade{
				{Title: "Quiz 1", Type: GradeQuiz, Score: 78.0},
				{Title: "Test 1", Type: GradeTest, Score: 82.0},
				{Title: "Exam 1", Type: GradeExam, Score: 88.0},
			},
		},
		{
			ID:        3,
			FirstName: "Alice",
			LastName:  "Johnson",
			Grades: []Grade{
				{Title: "Quiz 1", Type: GradeQuiz, Score: 92.0},
				{Title: "Test 1", Type: GradeTest, Score: 88.0},
				{Title: "Exam 1", Type: GradeExam, Score: 95.0},
			},
		},
		{
			ID:        4,
			FirstName: "Bob",
			LastName:  "Brown",
			Grades: []Grade{
				{Title: "Quiz 1", Type: GradeQuiz, Score: 88.0},
				{Title: "Test 1", Type: GradeTest, Score: 92.0},
				{Title: "Exam 1", Type: GradeExam, Score: 89.0},
			},
		},
		{
			ID:        5,
			FirstName: "Charlie",
			LastName:  "Davis",
			Grades: []Grade{
				{Title: "Quiz 1", Type: GradeQuiz, Score: 85.0},
				{Title: "Test 1", Type: GradeTest, Score: 89.0},
				{Title: "Exam 1", Type: GradeExam, Score: 91.0},
			},
		},
	}
}
