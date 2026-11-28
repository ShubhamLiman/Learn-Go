package main

import "fmt"

func main() {
	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	weekdays := days[:5]
	weekend := days[5:]
	fmt.Println(weekdays, weekend)
	weekend[0] = "SAT"
	fmt.Println(days)
	fmt.Println(len(weekdays), len(weekend))
}
