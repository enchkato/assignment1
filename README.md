# Assignment 1 – Go Basics

This is my Assignment 1 for Advanced Programming 1. It is one Go module with four small packages, and `main.go` has a menu to run each exercise.

- `library` – a library with books stored in a map. You can add, borrow and return books and list the available ones.
- `shapes` – four shapes (Rectangle, Circle, Square, Triangle) behind one `Shape` interface.
- `company` – full-time and part-time employees stored in one map through the `Employee` interface.
- `bank` – one `BankAccount` with deposit, withdraw, balance and transaction history.

## Project structure

```
assignment1/
├── go.mod
├── main.go
├── library/
│   ├── library.go
│   ├── library_test.go
│   └── menu.go
├── shapes/
│   ├── shapes.go
│   └── shapes_test.go
├── company/
│   ├── company.go
│   └── company_test.go
├── bank/
│   ├── bank.go
│   ├── bank_test.go
│   └── menu.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Requirements

Go 1.26 or newer. The project uses only the standard library.

## How to run

From the `assignment1` folder:

```
go run .
```

Main menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit. Library and Bank have their own menus, and 0 in them goes back to the main menu. Shapes and Company print their output and return to the main menu right away.

## Exercises and sample sessions

The menu header is printed again after every action. I left it out in the samples to keep them short.

### 1. Library

Add, Borrow, Return and List available. Errors are printed as `Error: ...`.

```
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: x
Author: y
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 4
B1 | The Go Programming Language | Donovan
```

### 2. Shapes

Creates a `[]Shape` with one of each shape and prints type, area and perimeter with two decimals. The triangle is 3-4-5.

```
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### 3. Company

Adds one full-time and one part-time employee, then tries to add a third one with an existing ID, then lists everyone. The order of the two employee lines can change between runs because the employees are in a map.

```
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Daniyar | Rate: 2500.00 | Hours: 80.0 | Pay: 200000.00
```

### 4. Bank

One account (KZ-0001). Deposit and Withdraw refuse amounts that are not allowed, and only successful operations go into the history.

```
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: abc
Error: invalid amount
> 1
Amount: 100
Deposited 100.00
> 2
Amount: 500
Error: insufficient funds: balance is 100.00
> 2
Amount: 40
Withdrew 40.00
> 3
Balance: 60.00
> 4
1. deposit 100.00
2. withdraw 40.00
```

## Checking the project

```
gofmt -w .
go vet ./...
go test ./...
```