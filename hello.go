package main

import "fmt"

func main() {
	var myMap = make(map[string]string)

	myMap["Employer"] = "Workada"
	myMap["Application"] = "VSCode"
	myMap["Work Type"] = "Calibration Task"

	fmt.Println("Employer:", myMap["Employer"])
	fmt.Println("Application:", myMap["Application"])
	fmt.Println("Work Type", myMap["Work Type"])
}
