package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type visit struct {
	specialization string
	date           string
}

type PatientNotFoundError struct {
	error
}

type VisitNotFoundError struct {
	error
}

func NewVisitNotFoundError() *VisitNotFoundError {
	return &VisitNotFoundError{errors.New("visit not found")}
}

func NewPatientNotFoundError() *PatientNotFoundError {
	return &PatientNotFoundError{errors.New("patient not found")}
}

func StringStandartize(raw string) string {
	return strings.ToUpper(strings.Join((strings.Fields(raw)), " "))
}

func PrintHistory(history []visit) {
	for _, visit := range history {
		fmt.Println(visit.specialization, visit.date)
	}
}

func readString(reader *bufio.Reader) (string, error) {
	str, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	str = StringStandartize(str)
	return str, nil
}

func readDate(reader *bufio.Reader) (string, error) {
	date, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	date = strings.TrimSpace(date)
	_, err = time.Parse(time.DateOnly, date)

	if err != nil {
		return "", fmt.Errorf("Invalid date: %s. Please enter valid date in the format YYYY-MM-DD:\n", date)
	}

	return date, nil
}

func Save(reader *bufio.Reader, visits map[string][]visit) error {
	var err error

	fmt.Printf("\nEnter fullname (ФИО):\n")
	fullname, err := readString(reader)
	if err != nil {
		return err
	}

	fmt.Println("Enter doctor's specialization:")
	specialization, err := readString(reader)
	if err != nil {
		return err
	}

	fmt.Println("Enter visit date in the format YYYY-MM-DD:")
	date, err := readDate(reader)
	if err != nil {
		return err
	}

	visits[fullname] = append(visits[fullname], visit{specialization, date})

	return nil
}

func GetHistory(reader *bufio.Reader, patientsVisits map[string][]visit) ([]visit, error) {
	var visits []visit
	var err error

	fmt.Printf("\nEnter fullname (ФИО):\n")
	fullname, err := reader.ReadString('\n')
	if err != nil {
		return visits, err
	}
	fullname = StringStandartize(fullname)

	visits, exists := patientsVisits[fullname]

	if !exists {
		err = NewPatientNotFoundError()
	}

	return visits, err
}

func GetLastVisit(reader *bufio.Reader, patientsVisits map[string][]visit) (string, error) {
	var res string
	var err error

	fmt.Printf("\nEnter fullname (ФИО):\n")
	fullname, err := readString(reader)
	if err != nil {
		return "", err
	}

	visits, exists := patientsVisits[fullname]
	if !exists {
		return "", NewPatientNotFoundError()
	}

	fmt.Println("Enter doctor's specialization:")
	specialization, err := readString(reader)
	if err != nil {
		return "", err
	}

	for _, visit := range visits {
		if visit.specialization == specialization && res < visit.date {
			res = visit.date
		}
	}

	if res == "" {
		err = NewVisitNotFoundError()
	}

	return res, err
}

func GetHistoryHandler(reader *bufio.Reader, patientsVisits map[string][]visit) {
	history, err := GetHistory(reader, patientsVisits)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	PrintHistory(history)
}

func GetLastVisitHandler(reader *bufio.Reader, patientsVisits map[string][]visit) {
	date, err := GetLastVisit(reader, patientsVisits)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	fmt.Println(date)
}

func SaveHandler(reader *bufio.Reader, patientsVisits map[string][]visit) {
	err := Save(reader, patientsVisits)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Println("Data not saved")
	} else {
		fmt.Println("Data saved")
	}
}
