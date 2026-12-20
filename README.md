# Assignment 1 – Go Basics

Console application organized into four Go packages (`library`, `shapes`, `company`, `bank`) with a top-level menu in `main.go`.

## Project Structure

- `main.go` — top-level menu (`1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit`)
- `library/` — book management (`Book`, `Library`, `NewLibrary`, interactive menu)
- `shapes/` — `Shape` interface and implementations (`Rectangle`, `Circle`, `Square`, `Triangle`)
- `company/` — `Employee` interface (`FullTimeEmployee`, `PartTimeEmployee`, `Company`)
- `bank/` — `BankAccount` with `Deposit`, `Withdraw`, `GetBalance`, `History`, and interactive menu

## How to Run

From the repository root:

```bash
go run .
```

Run tests and static checks:

```bash
go test ./...
go vet ./...
```

## Sample Sessions

### 1. Library

```text
=== Assignment 1 ===
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 1

=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 4
B1: "The Go Programming Language" by Donovan
> 0
```

### 2. Shapes

```text
=== Assignment 1 ===
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 2

=== Shapes ===
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### 3. Company

```text
=== Assignment 1 ===
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 3

=== Company ===
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 2500.00
Part-time | ID: 2 | Name: Dana | Hourly rate: 12.50 | Hours: 80.0 | Pay: 1000.00
```

### 4. Bank

```text
=== Assignment 1 ===
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 4

=== Bank ===
1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back
> 1
Amount: 100
Deposited 100.00.
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 2
Amount: 150
Error: insufficient funds: balance is 100.00, requested 150.00
> 2
Amount: 40
Withdrew 40.00.
> 3
Balance: 60.00
> 4
1. deposit 100.00
2. withdrawal 40.00
> 0
```
