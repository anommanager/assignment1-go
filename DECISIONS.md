# Design Decisions

## 1. Library and BankAccount

`Library` (`library/library.go`) stores books in `books map[string]Book` for O(1) lookup by unique `ID` in `AddBook`, `BorrowBook`, and `ReturnBook`. `BankAccount` (`bank/bank.go`) appends `Transaction` entries to a slice `transactions` to keep chronological order and allow repeated amounts. Swapping them would force linear scans in `Library` and lose transaction order in `BankAccount`.

## 2. Pointer receivers

`Deposit` and `Withdraw` on `*BankAccount` (`bank/bank.go`) need pointer receivers because they mutate `Balance` and `transactions`. With a value receiver `(a BankAccount)`, only a local copy would change, leaving `Balance` at `0` and `History()` empty. `TestDepositAndWithdrawRules` in `bank/bank_test.go` verifies this by expecting `GetBalance() == 60` and `len(a.History()) == 2`.

## 3. Polymorphism

`Company` (`company/company.go`) stores `FullTimeEmployee` and `PartTimeEmployee` in `employees map[uint64]Employee`, where `Employee` defines `GetDetails() string`. When `ListEmployees()` iterates over sorted IDs and calls `c.employees[id].GetDetails()`, Go dispatches to the concrete type's method automatically without type assertions.

## 4. Preserving book insertion order

To list available books in insertion order without replacing `books map[string]Book`, add `order []string` to `Library` (`library/library.go`) and append `b.ID` in `AddBook`. `ListAvailableBooks()` would then loop over `l.order` instead of `l.books` and keep books where `!b.IsBorrowed`, keeping O(1) ID lookups.

## 5. Checkpoint

During the December 19 checkpoint, `Library`, `Shapes` (3-4-5 triangle → `6.00` / `12.00`), and `Bank` rules passed; `ListAvailableBooks` was noted as the clearest name and `all` in `shapes.Demo()` as the least clear. Afterwards I unified the `library/menu.go` header (`=== Library ===`) and renamed `all` to `items` in `shapes/shapes.go`; remaining edge cases from the sweep are listed below.

## Checkpoint – week 2 practice, 19.12.2026

Ilya Koval, SE-2539. Reviewer: self-check.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 0:01, 0 hint(s) – Lost side.
- Change race: Withdrawal limit – 3/3 tests in 0:03.
- Recall: 3 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: `ListAvailableBooks` (`library/library.go`) – says what it returns.
- The least clear name, and why: `all` (`shapes/shapes.go`) – too generic.

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note                      |
| --- | --------------------------------------------------------------------------------- | ------- | ------------------------- |
| P1  | Four lowercase packages; only main.go has package main                            | OK      | –                         |
| P2  | go run . works and go vet ./... is clean                                          | OK      | –                         |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                         |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                         |
| L3  | AddBook refuses a duplicate ID                                                    | Problem | Empty ID not rejected     |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK      | –                         |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                         |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK      | –                         |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                         |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                         |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | Problem | Invalid sides return NaN  |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK      | –                         |
| C1  | Employee interface with GetDetails() string                                       | OK      | –                         |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK      | –                         |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK      | –                         |
| C4  | AddEmployee refuses a duplicate ID                                                | Problem | No nil Employee guard     |
| C5  | ListEmployees prints the details of every employee                                | OK      | –                         |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK      | –                         |
| B2  | Deposit refuses 0 and negative amounts                                            | Problem | NaN/Inf bypass <= 0       |
| B3  | Withdraw refuses 0, negative and more than the balance                            | Problem | NaN/Inf bypass checks     |
| B4  | GetBalance() returns the balance                                                  | OK      | –                         |
| B5  | Only successful operations go into the history                                    | OK      | –                         |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK      | –                         |

### Fix before Sunday 23:59

- [x] L7 – Unify `library/menu.go` header to `=== Library ===` _(Self-check)_
- [x] S3 – Rename `all` to `items` in `shapes/shapes.go` _(Self-check)_
- [ ] L3 – Reject empty `ID` in `AddBook` (`library/library.go`) _(Self-check)_
- [ ] S2 – Return `0` for invalid triangles in `Triangle.Area()` (`shapes/shapes.go`) _(Self-check)_
- [ ] C4 – Reject `nil` `Employee` in `AddEmployee` (`company/company.go`) _(Self-check)_
- [ ] B2 – Reject `NaN`/`Inf` in `Deposit` (`bank/bank.go`) _(Self-check)_
- [ ] B3 – Reject `NaN`/`Inf` in `Withdraw` (`bank/bank.go`) _(Self-check)_

### Ping-pong cards I answered

| Card             | Req. | Topic              | Result | My prediction                          | Did what A1 asks |
| ---------------- | ---- | ------------------ | ------ | -------------------------------------- | ---------------- |
| Lowercase it     | P1   | Packages and names | ✓      | –                                      | –                |
| x = append(x, …) | B5   | Slices and append  | ✓      | –                                      | –                |
| 3-4-5            | S2   | Interfaces         | ✓      | `Triangle area: 6.00 perimeter: 12.00` | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                      | Result |
| ------------------------------------------------------------------------------ | ---------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | `history []string`                             | ✗      |
| The exact error message when you borrow a book that does not exist.            | `book not found`                               | ~      |
| Which of your BankAccount methods have a pointer receiver?                     | `Deposit, Withdraw, GetBalance, History`       | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | `typeName(s)`                                  | ✓      |
| Key type and value type of the map in Company.                                 | `map[uint64]Employee`                          | ✓      |

### To revise before the Defence Quiz

- Slices and append – Lecture 1: append returns the new slice – always assign it.

### What I changed after the checkpoint

- Unified the `library/menu.go` header to `=== Library ===` and renamed `all` to `items` in `shapes/shapes.go`.
