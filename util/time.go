package util

import (
	"errors"
	"time"
)

type Times struct {
	PrevFrom string
	PrevTo   string
}

func GetPreviousDates(fromString, toString string) (string, string, error) {
	to, err := time.Parse(time.RFC3339, toString)
	if err != nil {
		return "", "", errors.New("Invalid 'to' date format.")
	}
	from, err := time.Parse(time.RFC3339, fromString)
	if err != nil {
		return "", "", errors.New("Invalid 'from' date format.")
	}

	duration := to.Sub(from)

	prevTo := from
	prevFrom := prevTo.Add(-duration)
	prevFromString := prevFrom.Format(time.RFC3339)
	prevToString := prevTo.Format(time.RFC3339)

	return prevFromString, prevToString, nil
}
