package accountingmodels

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Ledger struct {
	Metadata       Metadata `json:"metadata"`
	Name           string   `json:"name"`
	Parent         string   `json:"parent"`
	OpeningBalance float64  `json:"openingbalance"`
}

type LedgerRequest struct {
	StaticVariables []StaticVariable `json:"static_variables"`
	TallyMessage    []Ledger         `json:"tallymessage"`
}

func createLedgers(tallyURL, companyName string, ledgers []Ledger) error {
	// Build request body
	requestBody := LedgerRequest{
		StaticVariables: []StaticVariable{
			{Name: "svMstImportFormat", Value: "jsonex"},
			{Name: "svCurrentCompany", Value: companyName},
		},
		TallyMessage: ledgers,
	}

	// Marshal to JSON
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("error marshaling request: %v", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", tallyURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	// Set headers — exactly matching your working curl request
	req.Header.Set("content-type", "application/json")
	req.Header.Set("version", "1")
	req.Header.Set("tallyrequest", "Import")
	req.Header.Set("type", "Data")
	req.Header.Set("id", "All Masters")

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %v", err)
	}

	// Parse response
	var tallyResp TallyResponse
	if err := json.Unmarshal(body, &tallyResp); err != nil {
		return fmt.Errorf("error parsing response: %v", err)
	}

	// Check result
	result := tallyResp.Data.ImportResult
	fmt.Println("Results:")
	fmt.Printf("Created    : %d\n", result.Created)
	fmt.Printf("Altered    : %d\n", result.Altered)
	fmt.Printf("Ignored    : %d\n", result.Ignored)
	fmt.Printf("Errors     : %d\n", result.Errors)
	fmt.Printf("Exceptions : %d\n", result.Exceptions)

	return nil
}

func LedgerMain() {
	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	// Define ledgers to create
	// Add as many ledgers as you want here
	ledgers := []Ledger{
		{
			Metadata:       Metadata{Type: "Ledger", Action: "create", Name: "Test Ledger"},
			Name:           "Test Ledger",
			Parent:         "Sundry Debtors",
			OpeningBalance: 5000.00,
		},
		{
			Metadata:       Metadata{Type: "Ledger", Action: "create", Name: "ABC Traders"},
			Name:           "ABC Traders",
			Parent:         "Sundry Debtors",
			OpeningBalance: 10000.00,
		},
		{
			Metadata:       Metadata{Type: "Ledger", Action: "create", Name: "XYZ Company"},
			Name:           "XYZ Company",
			Parent:         "Sundry Creditors",
			OpeningBalance: 15000.00,
		},
		{
			Metadata:       Metadata{Type: "Ledger", Action: "create", Name: "HDFC Bank"},
			Name:           "HDFC Bank",
			Parent:         "Bank Accounts",
			OpeningBalance: 100000.00,
		},
		{
			Metadata:       Metadata{Type: "Ledger", Action: "create", Name: "Office Rent"},
			Name:           "Office Rent",
			Parent:         "Indirect Expenses",
			OpeningBalance: 0,
		},
	}

	fmt.Println("Creating Ledgers in TallyPrime...")
	fmt.Println("==================================")

	err := createLedgers(tallyURL, companyName, ledgers)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("==================================")
	fmt.Println("Done!")
}
