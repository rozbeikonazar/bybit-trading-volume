# bybit-trading-volume

An experimental Go client that automates spot buy/sell cycles on Bybit and tracks estimated commissions per account.

> **Live funds at risk.** Running the executable with a valid session can submit market orders and transfer USDT between wallets. There is no simulation mode or startup confirmation. Use the offline checks below to explore the project.

## Build and test

Use Go 1.22.8 or later. The first build may download Go modules.

```sh
git clone https://github.com/rozbeikonazar/bybit-trading-volume.git
cd bybit-trading-volume
go mod verify
go test ./...
go vet ./...
go build -o bybit-trading-volume .
```

These commands do not start the trading loop. Tests use synthetic data and require no exchange account.

## How the prototype works

Each account runs in its own goroutine after a staggered delay. The default market is GRASS/USDT. The client reads available balances, submits a market buy, then attempts to sell the available GRASS balance. **That balance can include holdings acquired before the program started.**

| Default in main.go | Meaning |
| --- | --- |
| CommissionRate = 0.001 | Estimated fee of 0.1% per side |
| transferThresholds = 5, 10, 15 | Estimated fee milestones that trigger a funding wallet check and can move the available USDT to the unified wallet |
| TargetCommission = 20 | Estimated fee target per account for this run |

For example, a 100 USDT buy followed by a sale adds 0.20 to the counter because the code uses the buy amount for both sides. It does not reconcile fills, execution prices or actual fees. The counter resets on restart. The target is **not a spending limit**.

## Configuration and privacy

The program reads a local JSON array from `accounts.json` in the working directory. Each entry has a `Token` (session cookie), `UserAgent` and optional `Proxy`. Keep this file private. Never include cookies, proxy credentials or raw exchange responses in issues or test fixtures.

The client uses private website endpoints. Their behavior can change without notice. Live compatibility is unverified. Review the exchange rules before use.

## Contributing

Run the checks above before opening a pull request. For balance parsing or rounding changes, include a synthetic input and the expected result. Useful next steps include a simulator and reconciliation against actual fills.

## License

[MIT](LICENSE)
