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
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | Problem | Header lacks ===          |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                         |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | Problem | Invalid sides return NaN  |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | Problem | Unclear slice name all    |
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

- [ ] L7 – Unify `library/menu.go` header to `=== Library ===` _(Self-check)_
- [ ] S3 – Rename `all` to `items` in `shapes/shapes.go` _(Self-check)_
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

(Write it here after you fix things, then commit.)
