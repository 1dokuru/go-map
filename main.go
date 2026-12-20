package main

import "fmt"

func main() {
	users := map[string]string{
		"dokuru":  "pass123",
		"user123": "hard-password",
	}
	users["Ivan"] = "how-to-exit-vim"

	var login string
	var pass string
	fmt.Print("Login: ")
	fmt.Scan(&login)
	checkUser, ok := users[login]
	if ok {
		fmt.Print("Password: ")
		fmt.Scan(&pass)
		if checkUser == pass {
			fmt.Printf("Welcome back, %s!!!\n", login)
		} else {
			fmt.Println("Incorrect password")
		}
	} else {
		fmt.Println("Incorrect login")
	}
}
