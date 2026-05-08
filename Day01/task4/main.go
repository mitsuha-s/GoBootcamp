package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	patientsVisits := make(map[string][]visit)
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter command:")

	for command, err := reader.ReadString('\n'); err == nil; command, err = reader.ReadString('\n') {
		switch strings.ToLower(strings.TrimSpace(command)) {
		case "save":
			SaveHandler(reader, patientsVisits)
		case "gethistory":
			GetHistoryHandler(reader, patientsVisits)
		case "getlastvisit":
			GetLastVisitHandler(reader, patientsVisits)
		default:
			fmt.Println("Unknown command. Expected Save, GetHistory or GetLastVisit")
		}
		fmt.Printf("\nEnter command:\n")
	}
}
