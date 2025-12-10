package main

import (
	"fmt"
	"math/big"
	"sync"
)

type ERC20 struct {
	name        string
	symbol      string
	decimals    uint8
	totalSupply *big.Int
	balances    map[string]*big.Int
	allowances  map[string]map[string]*big.Int
	mu          sync.RWMutex
}

func NewERC20(name, symbol string, decimals uint8, initialSupply *big.Int) *ERC20 {
	token := &ERC20{
		name:        name,
		symbol:      symbol,
		decimals:    decimals,
		totalSupply: new(big.Int).Set(initialSupply),
		balances:    make(map[string]*big.Int),
		allowances:  make(map[string]map[string]*big.Int),
	}
	token.balances["owner"] = new(big.Int).Set(initialSupply)
	return token
}

func (t *ERC20) Name() string {
	return t.name
}

func (t *ERC20) Symbol() string {
	return t.symbol
}

func (t *ERC20) Decimals() uint8 {
	return t.decimals
}

func (t *ERC20) TotalSupply() *big.Int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return new(big.Int).Set(t.totalSupply)
}

func (t *ERC20) BalanceOf(account string) *big.Int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	balance, exists := t.balances[account]
	if !exists {
		return big.NewInt(0)
	}
	return new(big.Int).Set(balance)
}

func (t *ERC20) Transfer(from, to string, amount *big.Int) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	fromBalance, exists := t.balances[from]
	if !exists {
		fromBalance = big.NewInt(0)
	}

	if fromBalance.Cmp(amount) < 0 {
		return fmt.Errorf("insufficient balance")
	}

	toBalance, exists := t.balances[to]
	if !exists {
		toBalance = big.NewInt(0)
	}

	t.balances[from] = new(big.Int).Sub(fromBalance, amount)
	t.balances[to] = new(big.Int).Add(toBalance, amount)

	return nil
}

func (t *ERC20) Approve(owner, spender string, amount *big.Int) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if _, exists := t.allowances[owner]; !exists {
		t.allowances[owner] = make(map[string]*big.Int)
	}

	t.allowances[owner][spender] = new(big.Int).Set(amount)
	return nil
}

func (t *ERC20) Allowance(owner, spender string) *big.Int {
	t.mu.RLock()
	defer t.mu.RUnlock()

	ownerAllowances, exists := t.allowances[owner]
	if !exists {
		return big.NewInt(0)
	}

	allowance, exists := ownerAllowances[spender]
	if !exists {
		return big.NewInt(0)
	}

	return new(big.Int).Set(allowance)
}

func (t *ERC20) TransferFrom(from, to, spender string, amount *big.Int) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	ownerAllowances, exists := t.allowances[from]
	if !exists {
		return fmt.Errorf("insufficient allowance")
	}

	allowance := ownerAllowances[spender]
	if allowance == nil || allowance.Cmp(amount) < 0 {
		return fmt.Errorf("insufficient allowance")
	}

	fromBalance := t.balances[from]
	if fromBalance == nil || fromBalance.Cmp(amount) < 0 {
		return fmt.Errorf("insufficient balance")
	}

	toBalance, exists := t.balances[to]
	if !exists {
		toBalance = big.NewInt(0)
	}

	t.balances[from] = new(big.Int).Sub(fromBalance, amount)
	t.balances[to] = new(big.Int).Add(toBalance, amount)
	t.allowances[from][spender] = new(big.Int).Sub(allowance, amount)

	return nil
}

func (t *ERC20) Mint(to string, amount *big.Int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	balance, exists := t.balances[to]
	if !exists {
		balance = big.NewInt(0)
	}

	t.balances[to] = new(big.Int).Add(balance, amount)
	t.totalSupply = new(big.Int).Add(t.totalSupply, amount)
}

func (t *ERC20) Burn(from string, amount *big.Int) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	balance, exists := t.balances[from]
	if !exists || balance.Cmp(amount) < 0 {
		return fmt.Errorf("insufficient balance to burn")
	}

	t.balances[from] = new(big.Int).Sub(balance, amount)
	t.totalSupply = new(big.Int).Sub(t.totalSupply, amount)

	return nil
}

func main() {
	token := NewERC20("MyToken", "MTK", 18, big.NewInt(1000000))

	fmt.Println("=== ERC20 Token Implementation ===")
	fmt.Printf("Token Name: %s\n", token.Name())
	fmt.Printf("Token Symbol: %s\n", token.Symbol())
	fmt.Printf("Decimals: %d\n", token.Decimals())
	fmt.Printf("Total Supply: %s\n", token.TotalSupply())
	fmt.Println()

	fmt.Println("--- Initial Balances ---")
	fmt.Printf("Owner balance: %s\n", token.BalanceOf("owner"))
	fmt.Printf("Alice balance: %s\n", token.BalanceOf("alice"))
	fmt.Println()

	fmt.Println("--- Transfer 100 tokens from owner to alice ---")
	err := token.Transfer("owner", "alice", big.NewInt(100))
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Owner balance: %s\n", token.BalanceOf("owner"))
	fmt.Printf("Alice balance: %s\n", token.BalanceOf("alice"))
	fmt.Println()

	fmt.Println("--- Approve 50 tokens for bob to spend from alice ---")
	err = token.Approve("alice", "bob", big.NewInt(50))
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Alice allowance for bob: %s\n", token.Allowance("alice", "bob"))
	fmt.Println()

	fmt.Println("--- Bob transfers 30 tokens from alice to charlie ---")
	err = token.TransferFrom("alice", "charlie", "bob", big.NewInt(30))
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Alice balance: %s\n", token.BalanceOf("alice"))
	fmt.Printf("Charlie balance: %s\n", token.BalanceOf("charlie"))
	fmt.Printf("Alice remaining allowance for bob: %s\n", token.Allowance("alice", "bob"))
	fmt.Println()

	fmt.Println("--- Mint 200 tokens to alice ---")
	token.Mint("alice", big.NewInt(200))
	fmt.Printf("Alice balance: %s\n", token.BalanceOf("alice"))
	fmt.Printf("Total Supply: %s\n", token.TotalSupply())
	fmt.Println()

	fmt.Println("--- Burn 50 tokens from alice ---")
	err = token.Burn("alice", big.NewInt(50))
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Alice balance: %s\n", token.BalanceOf("alice"))
	fmt.Printf("Total Supply: %s\n", token.TotalSupply())
}
