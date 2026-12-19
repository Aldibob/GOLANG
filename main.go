package main

import (
	"bufio"
	"fmt"
	bank "github/Aldi/GOLANG/bank"
	library "github/Aldi/GOLANG/library"
	shape "github/Aldi/GOLANG/shapes"
	"strings"
)

func HandleUserAddBook(lib *library.Library, scanner *bufio.Scanner) {
	fmt.Println("ID: ")
	scanner.Scan()
	id := strings.TrimSpace(scanner.Text())

	fmt.Println("Title: ")
	scanner.Scan()
	title := strings.TrimSpace(scanner.Text())

	fmt.Println("Author")
	scanner.Scan()
	author := strings.TrimSpace(scanner.Text())

	book := library.Book{
		ID:     id,
		Title:  title,
		Author: author,
	}

	if err := lib.AddBook(book); err != nil {
		fmt.Println("Error: ", err)
		return
	}
	fmt.Println("Book was added")
}

func main() {
	var shapes [4]shape.Shape = [4]shape.Shape{
		shape.Rectangle{Width: 10, Height: 5},
		shape.Circle{Radius: 5},
		shape.Square{Side: 4},
		shape.Triangle{SideA: 4, SideB: 5, SideC: 6},
	}

	for _, shape := range shapes {
		fmt.Printf("Rectangle area: %.2f perimeter: %.2f\n", shape.Area(), shape.Perimeter())

	}

	/*com := company.NewCompany()
	partTimeEmp := company.PartTimeEmployee{
		ID:          1,
		Name:        "John",
		HourlyRate:  10.5,
		HoursWorked: 12,
	}
	if err := com.AddEmployee(1, partTimeEmp); err != nil {
		fmt.Println("Error: ", err)
	}

	fullTimeEmp := company.FullTimeEmployee{
		ID:            2,
		Name:          "Silver",
		MonthlySalary: 12000,
	}
	if err := com.AddEmployee(2, fullTimeEmp); err != nil {
		fmt.Println("Error: ", err)
	}

	com.ListEmployees()*/

	bankAcc := bank.BankAccount{
		AccountNumber: "1",
		HolderName:    "Shepard",
		Balance:       1200.5,
	}
	if err := bankAcc.Deposit(1200.5); err != nil {
		fmt.Println("Error: ", err)
	}

	fmt.Println("Balance:", bankAcc.GetBalance())

	/*lib := library.NewLibrary()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("1. Add  2. Borrow  3.Return  4.List available  0. Exit")
		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			HandleUserAddBook(lib, scanner)
		case "2":
			fmt.Print("ID: ")
			if scanner.Scan() {
				id := strings.TrimSpace(scanner.Text())
				if err := lib.BorrowBook(id); err != nil {
					fmt.Println("Ошибка:", err)
				} else {
					fmt.Println("Книга выдана!")
				}
			}

		case "3":
			fmt.Print("ID: ")
			if scanner.Scan() {
				id := strings.TrimSpace(scanner.Text())
				if err := lib.ReturnBook(id); err != nil {
					fmt.Println("Ошибка:", err)
				} else {
					fmt.Println("Книга возвращена!")
				}
			}
		case "4":
			lib.ListAvailableBooks()
		case "0":
			return

		default:
			fmt.Println("Unknown command, choose from 0 to 4")
		}
	}*/

}
