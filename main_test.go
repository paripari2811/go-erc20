package main

import (
	"math/big"
	"testing"
)

func TestNewERC20(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	if token.Name() != "TestToken" {
		t.Errorf("expected name TestToken, got %s", token.Name())
	}

	if token.Symbol() != "TST" {
		t.Errorf("expected symbol TST, got %s", token.Symbol())
	}

	if token.Decimals() != 18 {
		t.Errorf("expected decimals 18, got %d", token.Decimals())
	}

	if token.TotalSupply().Cmp(big.NewInt(1000)) != 0 {
		t.Errorf("expected total supply 1000, got %s", token.TotalSupply())
	}

	if token.BalanceOf("owner").Cmp(big.NewInt(1000)) != 0 {
		t.Errorf("expected owner balance 1000, got %s", token.BalanceOf("owner"))
	}
}

func TestBalanceOf(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	balance := token.BalanceOf("owner")
	if balance.Cmp(big.NewInt(1000)) != 0 {
		t.Errorf("expected balance 1000, got %s", balance)
	}

	nonExistentBalance := token.BalanceOf("nonexistent")
	if nonExistentBalance.Cmp(big.NewInt(0)) != 0 {
		t.Errorf("expected balance 0 for nonexistent account, got %s", nonExistentBalance)
	}
}

func TestTransfer(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	err := token.Transfer("owner", "alice", big.NewInt(100))
	if err != nil {
		t.Fatalf("transfer failed: %v", err)
	}

	if token.BalanceOf("owner").Cmp(big.NewInt(900)) != 0 {
		t.Errorf("expected owner balance 900, got %s", token.BalanceOf("owner"))
	}

	if token.BalanceOf("alice").Cmp(big.NewInt(100)) != 0 {
		t.Errorf("expected alice balance 100, got %s", token.BalanceOf("alice"))
	}
}

func TestTransferInsufficientBalance(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	err := token.Transfer("owner", "alice", big.NewInt(2000))
	if err == nil {
		t.Error("expected error for insufficient balance, got nil")
	}

	if err.Error() != "insufficient balance" {
		t.Errorf("expected 'insufficient balance' error, got %v", err)
	}
}

func TestApprove(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	err := token.Approve("owner", "spender", big.NewInt(200))
	if err != nil {
		t.Fatalf("approve failed: %v", err)
	}

	allowance := token.Allowance("owner", "spender")
	if allowance.Cmp(big.NewInt(200)) != 0 {
		t.Errorf("expected allowance 200, got %s", allowance)
	}
}

func TestAllowance(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	allowance := token.Allowance("owner", "spender")
	if allowance.Cmp(big.NewInt(0)) != 0 {
		t.Errorf("expected initial allowance 0, got %s", allowance)
	}

	token.Approve("owner", "spender", big.NewInt(500))

	allowance = token.Allowance("owner", "spender")
	if allowance.Cmp(big.NewInt(500)) != 0 {
		t.Errorf("expected allowance 500, got %s", allowance)
	}
}

func TestTransferFrom(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	token.Approve("owner", "spender", big.NewInt(200))

	err := token.TransferFrom("owner", "alice", "spender", big.NewInt(100))
	if err != nil {
		t.Fatalf("transferFrom failed: %v", err)
	}

	if token.BalanceOf("owner").Cmp(big.NewInt(900)) != 0 {
		t.Errorf("expected owner balance 900, got %s", token.BalanceOf("owner"))
	}

	if token.BalanceOf("alice").Cmp(big.NewInt(100)) != 0 {
		t.Errorf("expected alice balance 100, got %s", token.BalanceOf("alice"))
	}

	allowance := token.Allowance("owner", "spender")
	if allowance.Cmp(big.NewInt(100)) != 0 {
		t.Errorf("expected remaining allowance 100, got %s", allowance)
	}
}

func TestTransferFromInsufficientAllowance(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	token.Approve("owner", "spender", big.NewInt(50))

	err := token.TransferFrom("owner", "alice", "spender", big.NewInt(100))
	if err == nil {
		t.Error("expected error for insufficient allowance, got nil")
	}

	if err.Error() != "insufficient allowance" {
		t.Errorf("expected 'insufficient allowance' error, got %v", err)
	}
}

func TestTransferFromNoApproval(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	err := token.TransferFrom("owner", "alice", "spender", big.NewInt(100))
	if err == nil {
		t.Error("expected error for no approval, got nil")
	}

	if err.Error() != "insufficient allowance" {
		t.Errorf("expected 'insufficient allowance' error, got %v", err)
	}
}

func TestTransferFromInsufficientBalance(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	token.Transfer("owner", "alice", big.NewInt(50))
	token.Approve("alice", "spender", big.NewInt(200))

	err := token.TransferFrom("alice", "bob", "spender", big.NewInt(100))
	if err == nil {
		t.Error("expected error for insufficient balance, got nil")
	}

	if err.Error() != "insufficient balance" {
		t.Errorf("expected 'insufficient balance' error, got %v", err)
	}
}

func TestMint(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	token.Mint("alice", big.NewInt(500))

	if token.BalanceOf("alice").Cmp(big.NewInt(500)) != 0 {
		t.Errorf("expected alice balance 500, got %s", token.BalanceOf("alice"))
	}

	if token.TotalSupply().Cmp(big.NewInt(1500)) != 0 {
		t.Errorf("expected total supply 1500, got %s", token.TotalSupply())
	}
}

func TestBurn(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	err := token.Burn("owner", big.NewInt(200))
	if err != nil {
		t.Fatalf("burn failed: %v", err)
	}

	if token.BalanceOf("owner").Cmp(big.NewInt(800)) != 0 {
		t.Errorf("expected owner balance 800, got %s", token.BalanceOf("owner"))
	}

	if token.TotalSupply().Cmp(big.NewInt(800)) != 0 {
		t.Errorf("expected total supply 800, got %s", token.TotalSupply())
	}
}

func TestBurnInsufficientBalance(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	err := token.Burn("owner", big.NewInt(2000))
	if err == nil {
		t.Error("expected error for insufficient balance, got nil")
	}

	if err.Error() != "insufficient balance to burn" {
		t.Errorf("expected 'insufficient balance to burn' error, got %v", err)
	}
}

func TestBurnNonExistentAccount(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	err := token.Burn("nonexistent", big.NewInt(100))
	if err == nil {
		t.Error("expected error for burning from nonexistent account, got nil")
	}
}

func TestMultipleTransfers(t *testing.T) {
	token := NewERC20("TestToken", "TST", 18, big.NewInt(1000))

	token.Transfer("owner", "alice", big.NewInt(100))
	token.Transfer("owner", "bob", big.NewInt(200))
	token.Transfer("alice", "charlie", big.NewInt(50))

	if token.BalanceOf("owner").Cmp(big.NewInt(700)) != 0 {
		t.Errorf("expected owner balance 700, got %s", token.BalanceOf("owner"))
	}

	if token.BalanceOf("alice").Cmp(big.NewInt(50)) != 0 {
		t.Errorf("expected alice balance 50, got %s", token.BalanceOf("alice"))
	}

	if token.BalanceOf("bob").Cmp(big.NewInt(200)) != 0 {
		t.Errorf("expected bob balance 200, got %s", token.BalanceOf("bob"))
	}

	if token.BalanceOf("charlie").Cmp(big.NewInt(50)) != 0 {
		t.Errorf("expected charlie balance 50, got %s", token.BalanceOf("charlie"))
	}

	if token.TotalSupply().Cmp(big.NewInt(1000)) != 0 {
		t.Errorf("expected total supply 1000, got %s", token.TotalSupply())
	}
}
