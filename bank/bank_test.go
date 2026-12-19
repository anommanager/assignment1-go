package bank

import "testing"

func TestDepositAndWithdrawRules(t *testing.T) {
	a := NewBankAccount("1", "Test")

	if err := a.Deposit(0); err == nil {
		t.Error("deposit of 0 should fail")
	}
	if err := a.Deposit(100); err != nil {
		t.Fatalf("deposit 100: %v", err)
	}
	if err := a.Withdraw(150); err == nil {
		t.Error("withdrawal above balance should fail")
	}
	if err := a.Withdraw(40); err != nil {
		t.Fatalf("withdraw 40: %v", err)
	}
	if got := a.GetBalance(); got != 60 {
		t.Errorf("balance = %.2f, want 60.00", got)
	}
	if got := len(a.History()); got != 2 {
		t.Errorf("history has %d entries, want 2 (only successful ones)", got)
	}
}
