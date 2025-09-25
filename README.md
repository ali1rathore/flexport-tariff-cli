# Flexport Tariff CLI

Automates tariff lookups on tariffs.flexport.com and returns results as JSON.

## Installation

```bash
go mod download
go run github.com/playwright-community/playwright-go/cmd/playwright@v0.5200.1 install chromium
```

## Usage

```bash
go run main.go --hts <HTS_CODE> [options]
```

### Options

- `--hts` - HTS Code (required)
- `--country` - Country of origin (default: "Germany")
- `--code` - Country code (default: "DE")
- `--value` - Shipment value in USD (default: "10000")
- `--save` - Save JSON to file (default: true)
- `--quiet` - Suppress status messages
- `--headless` - Run browser in headless mode (default: false)
- `--timeout` - Timeout in seconds (default: 30)

### Examples

```bash
# Basic usage (outputs JSON to stdout and saves to file, visible browser)
go run main.go --hts 8408100050

# Different country and value
go run main.go --hts 8408100050 --country "China" --code "CN" --value 25000

# Quiet mode (JSON only, no status messages)
go run main.go --hts 8408100050 --quiet

# Headless mode (run in background)
go run main.go --hts 8408100050 --headless

# Don't save to file
go run main.go --hts 8408100050 --save=false
```

## Automotive HTS Codes

Verified working HTS codes for automotive products:

### Vehicles
- `8711200060` - Motorcycles (50-250cc)

### Engines
- `8408100050` - Marine diesel engines (>746kW)

### Electrical Components
- `8507100060` - Lead-acid batteries (automotive)

### Example Usage
```bash
# German marine diesel engines
go run main.go --hts 8408100050 --country "Germany" --code "DE"

# Chinese EV batteries
go run main.go --hts 8507100060 --country "China" --code "CN"

# Vietnamese motorcycles
go run main.go --hts 8711200060 --country "Vietnam" --code "VN"
```

### Other Common HTS Codes
```bash
# Vietnamese cotton t-shirts
go run main.go --hts 6109100012 --country "Vietnam" --code "VN"

# Vietnamese bicycles
go run main.go --hts 8712002500 --country "Vietnam" --code "VN"
```

## Output

Returns JSON with:
- HTS code and description
- Duty rate and fees
- Special codes (e.g., IEEPA tariffs)
- Trade statistics

```json
{
  "hts_code": "8408100050",
  "description": "Compression-ignition internal combustion piston engines...",
  "country": "Germany",
  "duty_rate": "15.00%",
  "base_duty": "Free",
  "additional_fees": {
    "Harbor Maintenance Fee": "$13",
    "Merchandise Processing Fee": "$35"
  },
  "special_codes": [
    {
      "code": "9903.02.20",
      "description": "IEEPA European Union (<15% base duty)",
      "rate": "15%",
      "amount": "$1,500"
    }
  ]
}
```

# Compiling for MacOS:

```bash
GOOS=darwin GOARCH=arm64 go build -o flexport-tariff-macos-arm64 main.go
```