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
	fmt.Scan(&login)
	for i := range users {
		if i == login {
			fmt.Println("Welcome,", login)
			fmt.Scan(&pass)
			checkUser, ok := users[login]
			if ok && checkUser == pass {
				fmt.Println("Congratulations!!!")
			} else {
				fmt.Println("Incorrect password")
			}
		}
	}
}
