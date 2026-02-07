package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// SimulationResult represents the result of a transaction simulation
type SimulationResult struct {
	Success     bool     `json:"success"`
	GasUsed     string   `json:"gas_used,omitempty"`
	GasCost     string   `json:"gas_cost,omitempty"`
	Status      string   `json:"status"`
	Warnings    []string `json:"warnings,omitempty"`
	Errors      []string `json:"errors,omitempty"`
	BalanceChange map[string]string `json:"balance_change,omitempty"`
}

// Simulator handles transaction simulation
type Simulator struct {
	rpcURL string
}

// NewSimulator creates a new simulator instance
func NewSimulator(rpcURL string) *Simulator {
	if rpcURL == "" {
		rpcURL = "https://eth.drpc.org"
	}
	return &Simulator{rpcURL: rpcURL}
}

// Simulate simulates a transaction using cast
func (s *Simulator) Simulate(from, to, value, data string) (*SimulationResult, error) {
	result := &SimulationResult{
		Success:  false,
		Status:   "pending",
		Warnings: []string{},
		Errors:   []string{},
	}

	// Build cast command
	args := []string{
		"cast", "call",
		"--rpc-url", s.rpcURL,
		from,
		to,
	}

	if value != "" && value != "0" {
		args = append(args, "--value", value)
	}

	if data != "" {
		args = append(args, data)
	}

	// Execute simulation
	cmd := exec.Command(args[0], args[1:]...)
	output, err := cmd.CombinedOutput()

	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Simulation failed: %s", string(output)))
		result.Status = "failed"
		return result, nil
	}

	// Parse output
	result.Success = true
	result.Status = "success"
	
	// Try to estimate gas
	gasArgs := []string{
		"cast", "estimate",
		"--rpc-url", s.rpcURL,
		from,
		to,
	}
	
	if value != "" && value != "0" {
		gasArgs = append(gasArgs, "--value", value)
	}
	
	if data != "" {
		gasArgs = append(gasArgs, data)
	}

	gasCmd := exec.Command(gasArgs[0], gasArgs[1:]...)
	gasOutput, gasErr := gasCmd.CombinedOutput()
	
	if gasErr == nil {
		result.GasUsed = strings.TrimSpace(string(gasOutput))
		
		// Calculate gas cost (rough estimate at 10 gwei)
		// In production, fetch real gas price
		result.GasCost = "~" + result.GasUsed + " * gas_price"
	}

	// Add warnings based on transaction type
	if data != "" {
		result.Warnings = append(result.Warnings, "Transaction contains calldata — verify destination contract")
		
		// Check for common dangerous patterns
		if strings.Contains(data, "0xa9059cbb") {
			result.Warnings = append(result.Warnings, "ERC-20 transfer detected — verify recipient address")
		}
		if strings.Contains(data, "0x095ea7b3") {
			result.Warnings = append(result.Warnings, "⚠️  APPROVAL DETECTED — this grants token spending rights")
		}
		if strings.Contains(data, "0x23b872dd") {
			result.Warnings = append(result.Warnings, "ERC-20 transferFrom detected — verify sender has approved tokens")
		}
	}

	return result, nil
}

func printUsage() {
	fmt.Println("🔬 Transaction Simulator")
	fmt.Println("Test transactions before executing on mainnet")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  tx-sim simulate --from <addr> --to <addr> [--value <wei>] [--data <calldata>]")
	fmt.Println("  tx-sim decode <calldata>")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  tx-sim simulate --from 0x123... --to 0x456... --value 1000000000000000000")
	fmt.Println("  tx-sim simulate --from 0x123... --to 0xA0b86a33E6441e0A421e56e4773C33D0e53Ee1f4 --data 0xa9059cbb...")
	fmt.Println("  tx-sim decode 0xa9059cbb000000000000000000000000...")
	fmt.Println()
	fmt.Println("Environment:")
	fmt.Println("  ETH_RPC_URL - Ethereum RPC endpoint (default: https://eth.drpc.org)")
	fmt.Println("  BASE_RPC_URL - Base RPC endpoint (default: https://mainnet.base.org)")
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "simulate":
		if len(os.Args) < 3 {
			fmt.Println("❌ Please provide simulation parameters")
			fmt.Println("Usage: tx-sim simulate --from <addr> --to <addr> [--value <wei>] [--data <calldata>]")
			os.Exit(1)
		}

		// Parse flags
		var from, to, value, data, network string
		for i := 2; i < len(os.Args); i++ {
			switch os.Args[i] {
			case "--from":
				if i+1 < len(os.Args) {
					from = os.Args[i+1]
					i++
				}
			case "--to":
				if i+1 < len(os.Args) {
					to = os.Args[i+1]
					i++
				}
			case "--value":
				if i+1 < len(os.Args) {
					value = os.Args[i+1]
					i++
				}
			case "--data":
				if i+1 < len(os.Args) {
					data = os.Args[i+1]
					i++
				}
			case "--network":
				if i+1 < len(os.Args) {
					network = os.Args[i+1]
					i++
				}
			}
		}

		if from == "" || to == "" {
			fmt.Println("❌ --from and --to addresses are required")
			os.Exit(1)
		}

		// Get RPC URL based on network
		rpcURL := os.Getenv("ETH_RPC_URL")
		if rpcURL == "" {
			rpcURL = "https://eth.drpc.org"
		}
		
		if network == "base" {
			rpcURL = os.Getenv("BASE_RPC_URL")
			if rpcURL == "" {
				rpcURL = "https://mainnet.base.org"
			}
		}

		simulator := NewSimulator(rpcURL)
		
		fmt.Println("🔬 Simulating transaction...")
		fmt.Printf("   From: %s\n", from)
		fmt.Printf("   To: %s\n", to)
		if value != "" {
			fmt.Printf("   Value: %s wei\n", value)
		}
		if data != "" {
			fmt.Printf("   Data: %s...\n", data[:min(50, len(data))])
		}
		fmt.Println()

		result, err := simulator.Simulate(from, to, value, data)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			os.Exit(1)
		}

		output, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(output))

	case "decode":
		if len(os.Args) < 3 {
			fmt.Println("❌ Please provide calldata to decode")
			os.Exit(1)
		}

		calldata := os.Args[2]
		
		// Use cast to decode
		cmd := exec.Command("cast", "4byte", calldata[:10])
		output, err := cmd.CombinedOutput()
		
		if err != nil {
			fmt.Printf("❌ Could not decode: %s\n", string(output))
			os.Exit(1)
		}

		fmt.Println("📋 Decoded calldata:")
		fmt.Printf("   Selector: %s\n", calldata[:10])
		fmt.Printf("   Function: %s", string(output))
		
		if len(calldata) > 10 {
			fmt.Printf("   Params: %s...\n", calldata[10:min(74, len(calldata))])
		}

	default:
		printUsage()
		os.Exit(1)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
