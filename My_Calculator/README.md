# 🧮 Go Command-Line Calculator

A simple terminal-based calculator built with Go as part of the Learn2Earn training program.

## 📋 Features

- Addition
- Subtraction
- Multiplication
- Division
- Input validation (handles letters and invalid choices)
- Division by zero protection
- Loops until user exits

## 📁 Folder Structure

```
go-calculator/
├── main.go
└── README.md
```

## 🚀 How to Run

Make sure you have Go installed, then:

```bash
cd go-calculator
go run main.go
```

## 📊 Example Usage

```
1. Add
2. Subtract
3. Multiply
4. Divide
5. Exit

Enter your choice: 1
Enter first num: 10
Enter second num: 5
Result: 15
```

## ⚠️ Error Handling

| Situation | Response |
|-----------|----------|
| Division by zero | Prints error message, returns to menu |
| Letter typed as number | Prints error message, returns to menu |
| Invalid menu choice | Prints error message, returns to menu |

## 🧱 Built With

- [Go](https://golang.org/) — v1.21+

## 👤 Author

King Charles — The Originals Cohort, Learn2Earn Program
