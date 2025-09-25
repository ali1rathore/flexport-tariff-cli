package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"
	"github.com/spf13/cobra"
)

type TariffResult struct {
	HTSCode         string            `json:"hts_code"`
	Description     string            `json:"description"`
	Country         string            `json:"country"`
	CountryCode     string            `json:"country_code"`
	ShipmentValue   string            `json:"shipment_value"`
	DutyRate        string            `json:"duty_rate"`
	TotalDuties     string            `json:"total_duties"`
	LandedCost      string            `json:"landed_cost"`
	BaseDuty        string            `json:"base_duty"`
	AdditionalFees  map[string]string `json:"additional_fees"`
	TradeStatistics map[string]string `json:"trade_statistics"`
	Timestamp       string            `json:"timestamp"`
	SpecialCodes    []SpecialCode     `json:"special_codes,omitempty"`
}

type SpecialCode struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Rate        string `json:"rate"`
	Amount      string `json:"amount"`
}

var (
	htsCode     string
	country     string
	countryCode string
	value       string
	headless    bool
	timeout     int
	saveToFile  bool
	quiet       bool
)

var rootCmd = &cobra.Command{
	Use:   "flexport-tariff",
	Short: "CLI tool to search Flexport tariff information",
	Long: `A command-line tool that automates searching for tariff information
on the Flexport website using Playwright browser automation.`,
	Run: runTariffSearch,
}

func init() {
	rootCmd.Flags().StringVarP(&htsCode, "hts", "H", "", "HTS Code (required)")
	rootCmd.Flags().StringVarP(&country, "country", "c", "Germany", "Country of origin")
	rootCmd.Flags().StringVarP(&countryCode, "code", "C", "DE", "Country code (e.g., DE for Germany)")
	rootCmd.Flags().StringVarP(&value, "value", "v", "10000", "Shipment value in USD")
	rootCmd.Flags().BoolVarP(&headless, "headless", "l", false, "Run browser in headless mode")
	rootCmd.Flags().IntVarP(&timeout, "timeout", "t", 30, "Timeout in seconds")
	rootCmd.Flags().BoolVarP(&saveToFile, "save", "s", true, "Save JSON to file")
	rootCmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Quiet mode - only output JSON")

	rootCmd.MarkFlagRequired("hts")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runTariffSearch(cmd *cobra.Command, args []string) {
	// Only show header if not in quiet mode
	if !quiet {
		fmt.Fprintf(os.Stderr, "🚢 Flexport Tariff Search CLI\n")
		fmt.Fprintf(os.Stderr, "Searching HTS: %s from %s\n", htsCode, country)
	}

	// Initialize Playwright
	pw, err := playwright.Run()
	if err != nil {
		log.Fatalf("Failed to start Playwright: %v", err)
	}
	defer pw.Stop()

	// Launch browser
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: &headless,
	})
	if err != nil {
		log.Fatalf("Failed to launch browser: %v", err)
	}
	defer browser.Close()

	// Create context
	context, err := browser.NewContext()
	if err != nil {
		log.Fatalf("Failed to create browser context: %v", err)
	}
	defer context.Close()

	// Create page
	page, err := context.NewPage()
	if err != nil {
		log.Fatalf("Failed to create page: %v", err)
	}

	// Set timeout
	page.SetDefaultTimeout(float64(timeout * 1000))

	// Navigate to Flexport
	if _, err := page.Goto("https://tariffs.flexport.com/", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateLoad,
	}); err != nil {
		log.Fatalf("Failed to navigate: %v", err)
	}

	// Wait for the main form to be ready
	if _, err := page.WaitForSelector("input[placeholder*='HTS Code']", playwright.PageWaitForSelectorOptions{
		State: playwright.WaitForSelectorStateVisible,
	}); err != nil {
		log.Fatalf("Failed to find HTS input: %v", err)
	}

	// Set country if not using default
	if country != "China" || countryCode != "CN" {
		// Click country dropdown
		if err := page.Click("text=Country of Origin"); err == nil {
			// Wait for dropdown to be visible
			_, _ = page.WaitForSelector("text=Search country", playwright.PageWaitForSelectorOptions{
				State: playwright.WaitForSelectorStateVisible,
				Timeout: playwright.Float(2000),
			})

			// Try to find and click the country
			countrySelector := fmt.Sprintf("text=%s (%s)", country, countryCode)
			if err := page.Click(countrySelector, playwright.PageClickOptions{
				Timeout: playwright.Float(3000),
			}); err != nil {
				// If exact match fails, try partial match
				countrySelector = fmt.Sprintf("text=/%s/i", country)
				_ = page.Click(countrySelector, playwright.PageClickOptions{
					Timeout: playwright.Float(3000),
				})
			}
		}
	}

	// Enter HTS code
	if err := page.Fill("input[placeholder*='HTS Code']", htsCode); err != nil {
		log.Fatalf("Failed to enter HTS code: %v", err)
	}

	// Enter shipment value
	valueInput, err := page.QuerySelector("input[aria-label='Shipment Value (USD)']")
	if err == nil && valueInput != nil {
		valueInput.Fill(value)
	}

	// Wait for results - Playwright will auto-wait for elements to be ready
	// The calculation happens automatically when HTS code is entered
	_, _ = page.WaitForSelector("text=Calculation Results", playwright.PageWaitForSelectorOptions{
		Timeout: playwright.Float(10000),
		State: playwright.WaitForSelectorStateVisible,
	})

	// Also wait for the duty rate to appear
	_, _ = page.WaitForSelector("h4:has-text('DUTY RATE')", playwright.PageWaitForSelectorOptions{
		Timeout: playwright.Float(5000),
		State: playwright.WaitForSelectorStateVisible,
	})

	// Extract results
	result := extractResults(page)
	result.Timestamp = time.Now().Format(time.RFC3339)

	// Marshal to JSON
	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal JSON: %v", err)
	}

	// Output JSON to stdout
	fmt.Println(string(jsonData))

	// Save to file if requested
	if saveToFile {
		jsonFile := fmt.Sprintf("tariff-result-%s.json", htsCode)
		if err := os.WriteFile(jsonFile, jsonData, 0644); err == nil {
			if !quiet {
				fmt.Fprintf(os.Stderr, "\nJSON saved to: %s\n", jsonFile)
			}
		}
	}
}

func extractResults(page playwright.Page) TariffResult {
	result := TariffResult{
		HTSCode:        htsCode,
		Country:        country,
		CountryCode:    countryCode,
		ShipmentValue:  value,
		AdditionalFees: make(map[string]string),
		TradeStatistics: make(map[string]string),
		SpecialCodes:   []SpecialCode{},
	}

	// Try to extract description
	descElem, err := page.QuerySelector("td:has-text('Commodity Description') + td")
	if err == nil && descElem != nil {
		if desc, err := descElem.TextContent(); err == nil {
			result.Description = strings.TrimSpace(desc)
		}
	}

	// Extract duty rate and cost breakdown using JavaScript evaluation
	// This is more reliable than trying to navigate the DOM
	jsCode := `
		(() => {
			let result = {
				dutyRate: '',
				totalDuties: '',
				landedCost: '',
				baseDuty: '',
				fees: {},
				specialCodes: []
			};

			// Find duty rate - look for the large display value
			const allDivs = document.querySelectorAll('div');
			for (const div of allDivs) {
				const text = div.textContent.trim();
				// Look for percentage pattern like "15.00%"
				if (/^\d+\.\d{2}%$/.test(text)) {
					// Check if parent contains "DUTY RATE"
					let parent = div.parentElement;
					while (parent && parent.parentElement) {
						if (parent.textContent.includes('DUTY RATE')) {
							result.dutyRate = text;
							break;
						}
						parent = parent.parentElement;
					}
				}
				if (result.dutyRate) break;
			}

			// Find cost breakdown section - look for specific layout pattern
			const costSections = document.querySelectorAll('div');
			let foundCostBreakdown = false;

			for (let i = 0; i < costSections.length; i++) {
				const section = costSections[i];
				const text = section.textContent.trim();

				if (text === 'COST BREAKDOWN') {
					foundCostBreakdown = true;
					// Look at siblings for the actual values
					let parent = section.parentElement;
					if (parent) {
						const elements = parent.querySelectorAll('div');
						for (let j = 0; j < elements.length - 1; j++) {
							const label = elements[j].textContent.trim();
							const value = elements[j + 1] ? elements[j + 1].textContent.trim() : '';

							if (label === 'Total Duties' && value && value.startsWith('$')) {
								result.totalDuties = value;
							} else if (label === 'Landed Cost' && value && value.startsWith('$')) {
								result.landedCost = value;
							} else if (label.includes('Harbor Maintenance Fee') && value && value.startsWith('$')) {
								result.fees['Harbor Maintenance Fee'] = value;
							} else if (label.includes('Merchandise Processing Fee') && value && value.startsWith('$')) {
								result.fees['Merchandise Processing Fee'] = value;
							}
						}
					}
				}
			}

			// Alternative extraction for fees
			if (Object.keys(result.fees).length === 0) {
				const feePatterns = [
					{ key: 'Harbor Maintenance Fee', pattern: /Harbor Maintenance Fee.*?\$[\d,]+/ },
					{ key: 'Merchandise Processing Fee', pattern: /Merchandise Processing Fee.*?\$[\d,]+/ }
				];

				const pageText = document.body.textContent;
				feePatterns.forEach(({ key, pattern }) => {
					const match = pageText.match(pattern);
					if (match) {
						const value = match[0].match(/\$[\d,]+/);
						if (value) {
							result.fees[key] = value[0];
						}
					}
				});
			}

			// Extract special codes from the table
			const codeRows = document.querySelectorAll('table tr');
			codeRows.forEach(row => {
				const cells = row.querySelectorAll('td');
				if (cells.length >= 4) {
					const code = cells[0].textContent.trim();
					const desc = cells[1].textContent.trim();
					const rate = cells[2].textContent.trim();
					const amount = cells[3].textContent.trim();

					// Filter for actual codes (starts with number)
					if (code && /^\d/.test(code)) {
						result.specialCodes.push({
							code: code,
							description: desc,
							rate: rate,
							amount: amount
						});
					}
				}
			});

			// Get the base HTS code duty
			result.specialCodes.forEach(sc => {
				if (sc.code.includes('8408.10.00.50') && sc.rate === 'Free') {
					result.baseDuty = 'Free';
				}
			});

			return result;
		})()
	`

	// Execute JavaScript to extract data
	if jsResult, err := page.Evaluate(jsCode); err == nil {
		if resultMap, ok := jsResult.(map[string]interface{}); ok {
			// Extract duty rate
			if dutyRate, ok := resultMap["dutyRate"].(string); ok {
				result.DutyRate = dutyRate
			}

			// Extract total duties
			if totalDuties, ok := resultMap["totalDuties"].(string); ok {
				result.TotalDuties = totalDuties
			}

			// Extract landed cost
			if landedCost, ok := resultMap["landedCost"].(string); ok {
				result.LandedCost = landedCost
			}

			// Extract base duty
			if baseDuty, ok := resultMap["baseDuty"].(string); ok {
				result.BaseDuty = baseDuty
			}

			// Extract fees
			if fees, ok := resultMap["fees"].(map[string]interface{}); ok {
				for key, value := range fees {
					if strValue, ok := value.(string); ok {
						result.AdditionalFees[key] = strValue
					}
				}
			}

			// Extract special codes
			if codes, ok := resultMap["specialCodes"].([]interface{}); ok {
				for _, code := range codes {
					if codeMap, ok := code.(map[string]interface{}); ok {
						specialCode := SpecialCode{}
						if c, ok := codeMap["code"].(string); ok {
							specialCode.Code = c
						}
						if d, ok := codeMap["description"].(string); ok {
							specialCode.Description = d
						}
						if r, ok := codeMap["rate"].(string); ok {
							specialCode.Rate = r
						}
						if a, ok := codeMap["amount"].(string); ok {
							specialCode.Amount = a
						}
						if specialCode.Code != "" {
							result.SpecialCodes = append(result.SpecialCodes, specialCode)
						}
					}
				}
			}
		}
	}

	// Extract trade statistics
	jsStatsCode := `
		(() => {
			let stats = {};
			const tables = document.querySelectorAll('table');

			for (const table of tables) {
				const rows = table.querySelectorAll('tr');
				rows.forEach(row => {
					const cells = row.querySelectorAll('td');
					if (cells.length === 2) {
						const label = cells[0].textContent.trim();
						const value = cells[1].textContent.trim();

						if (label.includes('Total Customs Value')) {
							stats['Total Customs Value'] = value;
						} else if (label.includes('% of Global Imports')) {
							stats['% of Global Imports'] = value;
						} else if (label.includes('Duty Rate')) {
							stats['Average Duty Rate'] = value;
						} else if (label.includes('Total Duties') && !stats['Total Duties']) {
							stats['Total Duties'] = value;
						}
					}
				});
			}

			return stats;
		})()
	`

	// Execute JavaScript to extract trade statistics
	if jsStats, err := page.Evaluate(jsStatsCode); err == nil {
		if statsMap, ok := jsStats.(map[string]interface{}); ok {
			for key, value := range statsMap {
				if strValue, ok := value.(string); ok {
					result.TradeStatistics[key] = strValue
				}
			}
		}
	}

	return result
}

