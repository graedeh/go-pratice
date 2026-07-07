package main 

import (
	"fmt"
	"os"
	"bufio"
	"strconv"
	"strings"
	//"unicode"
)
func main() {
	var InputUser string 
	var InputUser1 string
    var operation string
	reader := bufio.NewReader(os.Stdin)
	for{
		fmt.Println("Select any operation to contine")
		fmt.Println("1. addition")
		fmt.Println("2. subtraction")
		fmt.Println("3. multiplication")
		fmt.Println("4. division")
		fmt.Println("5. exit calculator")

		fmt.Print("Enter operational number(1-5): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input")
			continue
		}
		InputUser = strings.TrimSpace(input)
		if operation == "1"{
			fmt.Print("Enter a value for addition: ")
		}
		if InputUser == "" {
			fmt.Println("Invalid. cannot be empty")
			continue
		}
		fmt.Println("Enter second value: ")
		option, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("error reading input", err)
			continue
		}
		InputUser1 = strings.TrimSpace(option)
		if InputUser1 == ""{
			fmt.Println("cannot be empty")
			continue
		}
		num1, _:= strconv.Atoi(InputUser)
		num2, _ := strconv.Atoi(InputUser1)
		result := num1 + num2
		fmt.Println(result)
		
	}

		 
}
