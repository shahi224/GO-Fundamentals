// package main

// import (
// 	"errors"
// 	"fmt"
// )

// func Devide(a, b float64) (float64, error) {
// 	if b == 0 {
// 		return 0, errors.New("can not devide by zero")
// 	}

// 	return a / b, nil
// }

// func main() {
// 	result, err := Devide(10, 5)
// 	if err != nil {
// 		fmt.Println("Error:", err)
// 	}

// 	fmt.Println("Result:", result)
// }

// 🧱 2️⃣ Custom Error Type (with Error() method)

// package main

// import "fmt"

// type DevideError struct {
// 	Dividend float64
// 	Divisor  float64
// }

// func (d DevideError) Error() string {
// 	return fmt.Sprintf("Can not divide %.2f by %.2f", d.Dividend, d.Divisor)
// }

// func Devide(a, b float64) (float64, error) {
// 	if b == 0 {
// 		return 0, &DevideError{Dividend: a, Divisor: b}
// 	}

// 	return a / b, nil
// }

// func main() {
// 	result, err := Devide(10, 0)

// 	if err != nil {
// 		fmt.Println("Error occur:", err)
// 	}

// 	fmt.Println("Result:", result)
// }

// 🧮 3️⃣ errors.Is()

// package main

// import (
// 	"errors"
// 	"fmt"
// )

// var ErrNotFound = errors.New("record not found")
// var ErrPermission = errors.New("permission denied")

// func GetUser(id int) error {
// 	if id == 0 {
// 		return ErrNotFound
// 	} else if id == 13 {
// 		return fmt.Errorf("Wrapped error: %w", ErrPermission)
// 	}
// 	return nil
// }

// func main() {

// 	err := GetUser(13)
// 	if errors.Is(err, ErrNotFound) {
// 		fmt.Println("user not found")
// 	} else if errors.Is(err, ErrPermission) {
// 		fmt.Println("Access denied!")
// 	} else if err != nil {
// 		fmt.Println("other error:", err)
// 	} else {
// 		fmt.Println("Success")
// 	}
// }

// 🧩 4️⃣ Example with errors.As() (Custom Type Check)

package main

import (
	"errors"
	"fmt"
)

type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found", e.Resource)
}

func FindFile(filename string) error {
	return &NotFoundError{Resource: filename}
}

func main() {
	err := FindFile("data.text")

	var nfErr *NotFoundError
	if errors.As(err, &nfErr) {
		fmt.Println("Custom error detected:", nfErr.Resource)
	} else {
		fmt.Println("Other error:", err)
	}
}
