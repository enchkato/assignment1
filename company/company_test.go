package company

import (
	"strings"
	"testing"
)

func TestAddEmployeeDuplicateID(t *testing.T) {
	c := NewCompany()
	if err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "A", MonthlySalary: 100}); err != nil {
		t.Fatal(err)
	}
	if err := c.AddEmployee(1, PartTimeEmployee{ID: 1, Name: "B"}); err == nil {
		t.Error("expected error for duplicate ID")
	}
}

func TestGetDetails(t *testing.T) {
	var e Employee = PartTimeEmployee{ID: 2, Name: "B", HourlyRate: 10, HoursWorked: 5}
	if !strings.Contains(e.GetDetails(), "Pay: 50.00") {
		t.Errorf("unexpected details: %s", e.GetDetails())
	}
}
