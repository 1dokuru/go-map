# go-map

A simple command-line tool for account management.

## Features

- Register new accounts or login with existing ones
- Accounts are saved in `output.json`
- Runs in a loop until you press Ctrl+D or Ctrl+C

## Usage

```bash
go run .
```

The program will ask for a login and password. If the account already exists, it checks the password. If not, it creates a new account and saves it to `output.json`.
