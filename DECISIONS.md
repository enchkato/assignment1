# DECISIONS

## 1. Map for books, slice for transactions

In library/library.go the `Library` struct keeps its books in `books map[string]Book`, with the book ID as the key. `AddBook`, `BorrowBook` and `ReturnBook` all start from an ID, so with a map each of them finds the book directly and does not loop over all books. In bank/bank.go `BankAccount` keeps `Transactions []Transaction`, because the history is a list that only grows: `Deposit` and `Withdraw` append to it and `printHistory` in bank/menu.go prints it from the first entry to the last. If I swapped them, the history in a map would come out in random order and I would need to invent a key for every transaction. The library in a slice would have to loop through all books to check for a duplicate ID in `AddBook`, and `BorrowBook` and `ReturnBook` would need a loop too.

## 2. Pointer receiver

`Deposit` in bank/bank.go has a pointer receiver, `(a *BankAccount)`, and `Withdraw` has one too. Both change `a.Balance` and add to `a.Transactions`. With a value receiver, Go copies the whole `BankAccount` when the method is called, so the changes happen on the copy and the real account stays the same. The balance would still be 0 and the history empty after a successful deposit, and there would be no error to show it. I checked this by changing `Deposit` to `(a BankAccount)` and running `go test ./bank`: `TestDepositAndWithdraw` failed with "balance = 0, want 100", and after I changed it back the test passed.

## 3. Two kinds of employees in one map

The `Employee` interface in company/company.go has one method, `GetDetails() string`, and both `FullTimeEmployee` and `PartTimeEmployee` have a method with that name, so both count as an `Employee`. `Company` keeps them in one map, `employees map[uint64]Employee`, so the map only knows about the interface. `ListEmployees` loops over the map and calls `e.GetDetails()` for each value. The interface value remembers which type is stored inside it, so Go calls the `GetDetails` of that type, and `ListEmployees` does not need a type switch. That is why the output has "Monthly salary" for the full-time employee and "Rate", "Hours" and "Pay" for the part-time one.

## 4. Change request: list in the order of adding (not implemented)

I would add a field `order []string` to the `Library` struct in library/library.go, because a Go map does not remember the order in which keys were added. `NewLibrary` would create it as an empty slice together with the map. In `AddBook` I would append `b.ID` to `order` only after the book is stored, so a rejected duplicate does not add the ID twice. `ListAvailableBooks` would loop over `order`, take each book from `books` by its ID and add it to the result only if `IsBorrowed` is false. `BorrowBook` and `ReturnBook` would not change, and the map still gives fast lookup by ID.

## 5. Checkpoint

I did not go to the checkpoint practice, so I did a self-check on 20 December with the five checks from the assignment. The check showed that `library/library.go` and `library/library_test.go` were missing from the repository: only `library/menu.go` was committed, so the project did not compile. I added both files in the commit "Add missing library.go and tests found in self-check", and after that `gofmt`, `go vet ./...` and `go test ./...` gave no problems. I also tried the cases from the list: adding book B1 twice gives `book with ID B1 already exists`, borrowing B7 gives `book B7 not found`, the 3-4-5 triangle prints area 6.00 and perimeter 12.00, and in the bank a deposit of 0 and a withdrawal of 500 from a balance of 100 are both refused, so the history has only the successful operations. For names, the clearest is `ListAvailableBooks` because it says what it returns, and the least clear is `sc` in the menu functions, which is short for the scanner; I kept it because it is a short name used in a small scope.