// Create, Write and Read a Text File

// package main

// import (
// 	"fmt"
// 	"os"
// )

// func main() {
// 	file, err := os.Create("Sample.text")
// 	if err != nil {
// 		fmt.Println("Error cretaing file:", err)
// 		return
// 	}
// 	defer file.Close()

// 	_, err = file.WriteString("Hello, this is shahid learning Go file handling\n")
// 	if err != nil {
// 		fmt.Println("Error writing to file:", err)
// 		return
// 	}
// 	fmt.Println("File written successfully")

// 	data, err := os.ReadFile("Sample.text")
// 	if err != nil {
// 		fmt.Println("error reading file:", err)
// 		return
// 	}
// 	fmt.Println("file content:")
// 	fmt.Println(string(data))
// }

// Read/Write JSON File (Common in APIs)

package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Patient struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	Cond string `json:"cond"`
}

func main() {
	Patients := []Patient{
		{"shahid", 24, "bad"},
		{"Amal", 25, "good"},
	}

	jsonData, err := json.MarshalIndent(Patients, "", "  ")
	if err != nil {
		fmt.Println("error converting json:", err)
		return
	}

	err = os.WriteFile("patients.json", jsonData, 0644)
	if err != nil {
		fmt.Println("Error writing file", err)
		return
	}
	fmt.Println("JSON data written to patients.json")

	data, err := os.ReadFile("patients.json")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	var readPatients []Patient
	err = json.Unmarshal(data, &readPatients)
	if err != nil {
		fmt.Println("error decoding JSON:", err)
		return
	}
	fmt.Println("Patients from file:")
	for _, P := range readPatients {
		fmt.Printf("Name: %s, Age:%d, Condition: %s\n", P.Name, P.Age, P.Cond)
	}
}
