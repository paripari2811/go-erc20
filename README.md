# go-erc20

A Go implementation of the ERC-20 token standard.

## What is ERC-20?

ERC-20 is a technical standard for fungible tokens on the Ethereum blockchain. It defines a common interface that allows tokens to be transferred, approved for spending by third parties, and queried for balances.

## Implementation

This project implements the core ERC-20 functions in Go:

| Function | Description |
|----------|-------------|
| `Name()` | Returns the token name |
| `Symbol()` | Returns the token symbol |
| `Decimals()` | Returns decimal places (typically 18) |
| `TotalSupply()` | Returns total token supply |
| `BalanceOf(account)` | Returns balance of an account |
| `Transfer(from, to, amount)` | Transfers tokens between accounts |
| `Approve(owner, spender, amount)` | Approves spending allowance |
| `Allowance(owner, spender)` | Returns approved spending amount |
| `TransferFrom(from, to, spender, amount)` | Transfers using allowance |

Additional functions:
- `Mint(to, amount)` - Creates new tokens
- `Burn(from, amount)` - Destroys tokens

## Usage

```go
token := NewERC20("MyToken", "MTK", 18, big.NewInt(1000000))

// Transfer tokens
token.Transfer("owner", "alice", big.NewInt(100))

// Approve and transfer from
token.Approve("alice", "bob", big.NewInt(50))
token.TransferFrom("alice", "charlie", "bob", big.NewInt(30))
```

## Run

```bash
go run main.go
```

## Test

```bash
go test -v
```
