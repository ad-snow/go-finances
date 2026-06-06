package main

import (
	"encoding/json"
	"fmt"
)

type BudgetItemType uint8

const (
	BudgetItemTypeIncome = iota
	BudgetItemTypeExpense
	BudgetItemTypeReservation
	BudgetItemTypePermanentReservation
)

var budgetItemTypeEnum = map[BudgetItemType]string{
	BudgetItemTypeIncome:               "Income",
	BudgetItemTypeExpense:              "Expense",
	BudgetItemTypeReservation:          "Reservation",
	BudgetItemTypePermanentReservation: "PermanentReservation",
}

func (b BudgetItemType) String() string {
	if s, ok := budgetItemTypeEnum[b]; ok {
		return s
	}

	panic(fmt.Sprintf("Unknown budgetItemTypeEnum value %d", b))
}

func (b BudgetItemType) MarshalJSON() ([]byte, error) {
	return json.Marshal(b.String())
}

func (b *BudgetItemType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	if t, err := BudgetItemTypeFromString(s); err != nil {
		return err
	} else {
		*b = *t
	}

	return nil
}

func BudgetItemTypeFromInt(id uint8) (*BudgetItemType, error) {
	result := BudgetItemType(id)
	if _, ok := budgetItemTypeEnum[result]; ok {
		return &result, nil
	}

	return nil, fmt.Errorf("Unknown budget item type id %d", id)
}

func BudgetItemTypeFromString(name string) (*BudgetItemType, error) {
	for t, n := range budgetItemTypeEnum {
		if n == name {
			return &t, nil
		}
	}

	return nil, fmt.Errorf("No budget item type %s found", name)
}
