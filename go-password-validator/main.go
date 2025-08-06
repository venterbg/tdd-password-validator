package main

import (
	"fmt"
	"go-password-validator/password"
)

func main() {
	fmt.Println("Hello from main!")
	password.ValidatePassword1("123456789Aa_")
}
