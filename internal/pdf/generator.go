package pdf

import (
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/pbutarbutar/api-challenge/internal/types"
)

func BuildStudentReport(s types.Student) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("Student Report", false)
	pdf.AddPage()

	// Header
	pdf.SetFont("Arial", "B", 18)
	pdf.Cell(0, 10, "Student Report")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(0, 6, fmt.Sprintf("Generated: %s", time.Now().Format(time.RFC1123)))
	pdf.Ln(10)

	// Basic info table
	row := func(label, value string) {
		pdf.SetFont("Arial", "B", 12)
		pdf.CellFormat(45, 8, label, "0", 0, "L", false, 0, "")
		pdf.SetFont("Arial", "", 12)
		pdf.MultiCell(0, 8, value, "0", "L", false)
	}

	fullName := fmt.Sprintf("%s %s", s.FirstName, s.LastName)
	row("Name", fullName)
	row("Email", s.Email)
	row("DOB", s.DOB)
	row("Gender", s.Gender)
	row("Class/Section", fmt.Sprintf("%s / %s", s.ClassName, s.Section))
	row("Roll Number", s.RollNumber)
	row("Guardian", s.Guardian)
	row("Phone", s.Phone)
	row("Address", s.Address)
	if s.GPA != nil {
		row("GPA", fmt.Sprintf("%.2f", *s.GPA))
	}

	// Footer
	pdf.Ln(6)
	pdf.SetFont("Arial", "I", 10)
	pdf.Cell(0, 6, "This is a system-generated document.")

	buf := make([]byte, 0)
	return pdf.OutputAndClose(fpdf.Bytes(&buf))
}
