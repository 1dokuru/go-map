package main

import "fmt"

func main() {
	users := map[string]string{
		"test.dev": "test-pass",
	}
	fmt.Println("Welcome to Account Master")
	login, password := LoginOrReg()
	checkUser, ok := users[login]
	if ok && checkUser == password {
		fmt.Println("Welcome back,", login)
	} else if ok && checkUser != password {
		fmt.Println("Error: Account already exists")
	} else {
		fmt.Println("Welcome to your new account:", login)
		users[login] = password
	}
}

func LoginOrReg() (string, string) {
	var login, password string
	fmt.Print("Login: ")
	_, err1 := fmt.Scan(&login)
	if err1 != nil {
		fmt.Println("Error:", err1)
	}
	fmt.Print("Password: ")
	_, err2 := fmt.Scan(&password)
	if err2 != nil {
		fmt.Println("Error:", err2)
	}
	return login, password
}
