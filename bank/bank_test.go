package bank

import "testing"

func TestDepositAndWithdraw(t *testing.T) {
	acc := &BankAccount{AccountNumber: "KZ-0001", HolderName: "Test"}

	if err := acc.Deposit(0); err == nil {
		t.Error("Deposit(0) must be refused")
	}
	if err := acc.Deposit(100); err != nil {
		t.Fatalf("Deposit(100): %v", err)
	}
	if acc.GetBalance() != 100 {
		t.Errorf("balance = %v, want 100", acc.GetBalance())
	}
	if err := acc.Withdraw(500); err == nil {
		t.Error("Withdraw above balance must be refused")
	}
	if err := acc.Withdraw(40); err != nil {
		t.Fatalf("Withdraw(40): %v", err)
	}
	if acc.GetBalance() != 60 {
		t.Errorf("balance = %v, want 60", acc.GetBalance())
	}
	if len(acc.Transactions) != 2 {
		t.Errorf("history has %d entries, want 2 (only successful ones)", len(acc.Transactions))
	}
}
