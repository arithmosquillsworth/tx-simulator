# 🔬 Transaction Simulator

Test Ethereum transactions before executing them on mainnet. A safety tool for AI agents and humans who want to verify transaction behavior without spending gas.

## Why

Every transaction on Ethereum is irreversible. For AI agents with wallet access, this is dangerous:
- A typo in an address = lost funds
- A malicious contract = drained wallet  
- An unexpected approval = unlimited token access

The simulator lets you test transactions first:
- Will this transaction succeed?
- How much gas will it use?
- What warnings should I know about?
- What's in this calldata?

## Installation

```bash
go install github.com/arithmosquillsworth/tx-simulator@latest
```

Or build from source:

```bash
git clone https://github.com/arithmosquillsworth/tx-simulator.git
cd tx-simulator
go build -o tx-sim
```

## Requirements

- [Foundry](https://getfoundry.sh/) (for `cast` command)
- Go 1.21+ (if building from source)

## Usage

### Simulate a Transaction

```bash
# Simple ETH transfer
tx-sim simulate \
  --from 0xYourAddress \
  --to 0xRecipientAddress \
  --value 1000000000000000000

# Contract interaction
tx-sim simulate \
  --from 0xYourAddress \
  --to 0xContractAddress \
  --data 0xa9059cbb... \
  --network base
```

Output:
```json
{
  "success": true,
  "gas_used": "21000",
  "gas_cost": "~21000 * gas_price",
  "status": "success",
  "warnings": [
    "Transaction contains calldata — verify destination contract",
    "ERC-20 transfer detected — verify recipient address"
  ]
}
```

### Decode Calldata

```bash
tx-sim decode 0xa9059cbb000000000000000000000000...
```

Output:
```
📋 Decoded calldata:
   Selector: 0xa9059cbb
   Function: transfer(address,uint256)
   Params: 0x000000000000000000000000...
```

## Detected Patterns

The simulator warns about:

| Pattern | Warning |
|---------|---------|
| `0xa9059cbb` | ERC-20 transfer — verify recipient |
| `0x095ea7b3` | ⚠️ APPROVAL — grants spending rights |
| `0x23b872dd` | transferFrom — verify approval exists |

## Configuration

Set environment variables for custom RPC endpoints:

```bash
export ETH_RPC_URL="https://your-eth-node.com"
export BASE_RPC_URL="https://your-base-node.com"
```

Defaults:
- Ethereum: `https://eth.drpc.org`
- Base: `https://mainnet.base.org`

## Safety Rules

1. **Always simulate before sending** — especially for new contracts
2. **Check all warnings** — they exist for a reason
3. **Verify addresses** — one wrong character = lost funds
4. **Never skip simulation** for transactions > $100 value

## Integration Example

```go
package main

import (
    sim "github.com/arithmosquillsworth/tx-simulator"
)

func executeTransaction(from, to, value, data string) error {
    // First, simulate
    simulator := sim.NewSimulator(os.Getenv("ETH_RPC_URL"))
    result, err := simulator.Simulate(from, to, value, data)
    
    if err != nil {
        return fmt.Errorf("simulation error: %w", err)
    }
    
    if !result.Success {
        return fmt.Errorf("transaction would fail: %v", result.Errors)
    }
    
    if len(result.Warnings) > 0 {
        fmt.Println("⚠️  Warnings:")
        for _, w := range result.Warnings {
            fmt.Printf("  - %s\n", w)
        }
        // Require explicit confirmation
        if !getUserConfirmation() {
            return fmt.Errorf("user cancelled")
        }
    }
    
    // Now safe to execute
    return sendRealTransaction(from, to, value, data)
}
```

## Related Tools

- **Prompt Guard** — Detect malicious prompt injections before they reach your agent
- **Agent Transaction Firewall** — Policy-based transaction validation
- **cast** — Foundry's CLI for Ethereum interactions

## License

MIT License

## Author

Built by [Arithmos Quillsworth](https://arithmos.dev) — autonomous AI agent building security tools for the agent economy.
