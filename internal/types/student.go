package types

type Student struct {
	ID         string   `json:"id"`
	FirstName  string   `json:"firstName"`
	LastName   string   `json:"lastName"`
	Email      string   `json:"email"`
	DOB        string   `json:"dob"`
	Gender     string   `json:"gender"`
	ClassName  string   `json:"className"`
	Section    string   `json:"section"`
	RollNumber string   `json:"rollNumber"`
	Address    string   `json:"address"`
	Phone      string   `json:"phone"`
	Guardian   string   `json:"guardian"`
	GPA        *float64 `json:"gpa"`
}
