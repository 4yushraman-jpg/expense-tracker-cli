package main

import (
	"encoding/json"
	"os"
)

const fileName = "expenses.json"

func SaveExpenses(expenses []Expense) error {
	data, err := json.MarshalIndent(expenses, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, data, 0644)
}

func LoadExpenses() ([]Expense, error) {
	_, err := os.Stat(fileName)
	if os.IsNotExist(err) {
		return []Expense{}, err
	}
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	var expenses []Expense
	err = json.Unmarshal(data, &expenses)
	if err != nil {
		return []Expense{}, err
	}
	return expenses, nil
}
