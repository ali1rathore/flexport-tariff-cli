#!/bin/bash

# Test verified HTS codes from README
# Always saves JSON files and runs in headful mode (visible browser)

echo "Testing Verified HTS Codes"
echo "============================"
echo ""

# Array of verified working HTS codes
declare -a codes=(
    # Automotive
    "8711200060:Motorcycles (50-250cc):Vietnam:VN"
    "8408100050:Marine diesel engines (>746kW):Germany:DE"
    "8507100060:Lead-acid batteries (automotive):China:CN"

    # Other products for testing
    "6109100012:Cotton t-shirts:Vietnam:VN"
    "8712002500:Bicycles:Vietnam:VN"
)

# Results summary
declare -i success_count=0
declare -i fail_count=0
declare -a failed_codes=()

# Test each code
for entry in "${codes[@]}"; do
    IFS=':' read -r hts_code description country country_code <<< "$entry"

    echo "Testing: $hts_code - $description ($country)"

    # Run the command and capture both stdout and stderr
    output=$(go run main.go --hts "$hts_code" --country "$country" --code "$country_code" --quiet 2>&1)
    exit_code=$?

    if [ $exit_code -eq 0 ]; then
        # Check if we got valid JSON with a description
        desc=$(echo "$output" | jq -r '.description' 2>/dev/null)

        if [ $? -eq 0 ] && [ "$desc" != "null" ] && [ "$desc" != "" ] && [ "$desc" != "Enter a valid commodity code to see description" ]; then
            duty_rate=$(echo "$output" | jq -r '.duty_rate' 2>/dev/null)
            echo "  ✓ SUCCESS - Duty Rate: ${duty_rate:-N/A}"
            ((success_count++))
        else
            echo "  ✗ FAILED - Invalid or no description returned"
            failed_codes+=("$hts_code:$description:$country")
            ((fail_count++))
        fi
    else
        echo "  ✗ FAILED - Command failed with exit code $exit_code"
        failed_codes+=("$hts_code:$description:$country")
        ((fail_count++))
    fi

    echo ""
done

# Print summary
echo "============================"
echo "Test Summary"
echo "============================"
echo "Total tested: $((success_count + fail_count))"
echo "Successful: $success_count"
echo "Failed: $fail_count"
echo ""

# List failed codes if any
if [ ${#failed_codes[@]} -gt 0 ]; then
    echo "Failed HTS Codes:"
    echo "-----------------"
    for failed in "${failed_codes[@]}"; do
        IFS=':' read -r code desc country <<< "$failed"
        echo "  - $code: $desc ($country)"
    done
    echo ""
fi

# Check if all JSON files were created
echo "Checking saved JSON files:"
echo "--------------------------"
ls -la tariff-result-*.json 2>/dev/null | tail -10
echo ""

if [ $fail_count -eq 0 ]; then
    echo "✅ All HTS codes tested successfully!"
    exit 0
else
    echo "⚠️  Some HTS codes failed. Please verify and update."
    exit 1
fi