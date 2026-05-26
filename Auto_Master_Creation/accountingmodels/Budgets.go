package accountingmodels

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// -----------------------------
// Budget Structures
// -----------------------------

type Budget struct {
	Metadata     BudgetMetadata `json:"metadata"`
	Name         string         `json:"name"`
	Parent       string         `json:"parent"`
	FromDate     string         `json:"fromdate"`
	ToDate       string         `json:"todate"`
	LanguageName []LanguageName `json:"language name"`
}

type BudgetMetadata struct {
	Type         string `json:"type"`
	Name         string `json:"name"`
	ReservedName string `json:"reservedname"`
}

type LanguageName struct {
	Name       []interface{} `json:"name"`
	LanguageID string        `json:"language id"`
}

type BudgetRequest struct {
	StaticVariables []StaticVariable `json:"static_variables"`
	TallyMessage    []Budget         `json:"tallymessage"`
}

// -----------------------------
// Create Budget Function
// -----------------------------

func CreateBudget(tallyURL, companyName string, budgets []Budget) error {

	requestBody := BudgetRequest{
		StaticVariables: []StaticVariable{
			{
				Name:  "svMstImportFormat",
				Value: "jsonex",
			},
			{
				Name:  "svCurrentCompany",
				Value: companyName,
			},
		},
		TallyMessage: budgets,
	}

	// Convert to JSON
	jsonBody, err := json.MarshalIndent(requestBody, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling request: %v", err)
	}

	// Print Request JSON
	fmt.Println("Request JSON:")
	fmt.Println(string(jsonBody))

	// Create HTTP Request
	req, err := http.NewRequest("POST", tallyURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	// Headers
	req.Header.Set("content-type", "application/json")
	req.Header.Set("version", "1")
	req.Header.Set("tallyrequest", "Import")
	req.Header.Set("type", "Data")
	req.Header.Set("id", "All Masters")

	// Send Request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	// Read Response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %v", err)
	}

	// Print Raw Response
	fmt.Println("\nRaw Response:")
	fmt.Println(string(body))

	// Parse Response
	var tallyResp TallyResponse
	if err := json.Unmarshal(body, &tallyResp); err != nil {
		return fmt.Errorf("error parsing response: %v", err)
	}

	// Print Results
	result := tallyResp.Data.ImportResult

	fmt.Println("\nResults:")
	fmt.Printf("Created    : %d\n", result.Created)
	fmt.Printf("Altered    : %d\n", result.Altered)
	fmt.Printf("Ignored    : %d\n", result.Ignored)
	fmt.Printf("Errors     : %d\n", result.Errors)
	fmt.Printf("Exceptions : %d\n", result.Exceptions)

	return nil
}

// -----------------------------
// Budget Main Function
// -----------------------------

func BudgetMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	budgets := []Budget{
		{
			Metadata: BudgetMetadata{
				Type:         "Budget",
				Name:         "Annual Budget 2025",
				ReservedName: "",
			},
			Name:     "Annual Budget 2025",
			Parent:   "\u0004 Primary",
			FromDate: "20250401",
			ToDate:   "20260331",

			LanguageName: []LanguageName{
				{
					Name: []interface{}{
						map[string]interface{}{
							"metadata": true,
							"type":     "String",
						},
						"Annual Budget 2025",
					},
					LanguageID: "1033",
				},
			},
		},
	}

	fmt.Println("Creating Budget in TallyPrime...")
	fmt.Println("=================================")

	err := CreateBudget(tallyURL, companyName, budgets)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("=================================")
	fmt.Println("Done!")
}
