package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error: Usage: expense-tracker <add|list> <arguments>")
		return
	}

	command := os.Args[1]
	switch command {
	case "add":
		AddExpense(os.Args[2:])
	case "list":
		ListExpenses()
	case "summary":
		TotalExpenses()
	case "delete":
		DeleteExpense(os.Args[2:])
	}
}

func AddExpense(args []string) {
	if len(args) < 2 {
		fmt.Println("Error: Usage: expense-tracker add description amount")
		return
	}

	desc := args[0]

	amnt, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Println("Invalid amount")
		return
	}

	newID := 1

	expenses, _ := LoadExpenses()
	if len(expenses) > 0 {
		newID = expenses[len(expenses)-1].ID + 1
	}

	newExpense := Expense{
		ID:          newID,
		Date:        time.Now(),
		Description: desc,
		Amount:      amnt,
	}

	expenses = append(expenses, newExpense)

	SaveExpenses(expenses)

	fmt.Printf("Expense added successfully (ID: %d)\n", newID)
}

func ListExpenses() {
	expenses, _ := LoadExpenses()
	if len(expenses) == 0 {
		fmt.Println("No Expenses found.")
		return
	}

	fmt.Printf("%-4s | %-10s | %-20s | %10s\n", "ID", "Date", "Description", "Amount")
	fmt.Println("-----+------------+----------------------+------------")

	for _, e := range expenses {
		fmt.Printf(
			"%-4d | %-10s | %-20s | %10d\n",
			e.ID,
			e.Date.Format("2006-01-02"),
			e.Description,
			e.Amount,
		)
	}
}

func TotalExpenses() {
	expenses, _ := LoadExpenses()
	total := 0

	for _, e := range expenses {
		total += e.Amount
	}

	fmt.Printf("Total expenses: %d\n", total)
}

func DeleteExpense(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: Usage: expense-tracker delete id")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	expenses, _ := LoadExpenses()

	found := false
	newExpenses := []Expense{}

	for _, e := range expenses {
		if e.ID == id {
			found = true
			continue
		}
		newExpenses = append(newExpenses, e)
	}

	if !found {
		fmt.Println("ID not found")
		return
	}

	SaveExpenses(newExpenses)

	fmt.Printf("Expense deleted successfully (ID: %d)\n", id)
}
