package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

const outputFile = "output.json"

type Users map[string]string

func main() {
	users := LoadUsers()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Login: ")
		if !scanner.Scan() {
			break
		}
		login := scanner.Text()

		fmt.Print("Password: ")
		if !scanner.Scan() {
			break
		}
		password := scanner.Text()

		checkUser, ok := users[login]
		if ok && checkUser == password {
			fmt.Println("Welcome back,", login)
		} else if ok {
			fmt.Println("Error: Account already exists")
		} else {
			fmt.Println("Welcome to your new account:", login)
			users[login] = password
			SaveUsers(users)
		}
	}

	SaveUsers(users)
}

func LoadUsers() Users {
	users := make(Users)

	data, err := os.ReadFile(outputFile)
	if err != nil {
		return users
	}

	if err := json.Unmarshal(data, &users); err != nil {
		return make(Users)
	}
	return users
}

func SaveUsers(users Users) {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		fmt.Println("Error saving:", err)
		return
	}
	if err := os.WriteFile(outputFile, data, 0644); err != nil {
		fmt.Println("Error saving:", err)
	}
}
