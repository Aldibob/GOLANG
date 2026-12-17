package company

import (
	"errors"
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            string
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          string
	Name        string
	HourlyRate  float64
	HoursWorked int
}

type Company struct {
	employees (map[uint64]Employee)
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %s, Name: %s, Monthly salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

func (p PartTimeEmployee) GetDetail() string {
	return fmt.Sprintf("ID: %s, Name: %s, Hourly rate: %.2f, Hours worked: %d", p.ID, p.Name, p.HourlyRate, p.HoursWorked)
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return errors.New("This ID already exists")
	}
	c.employees[id] = e
	return nil
}

func (c *Company) LiastEmployees() {

}
