package accountingmodels

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// -----------------------------------
// Scenario Structures
// -----------------------------------

type Scenario struct {
	Metadata       Metadata `json:"metadata"`
	Name           string   `json:"name"`
	IsScenario     bool     `json:"isscenario"`
	IncludeActuals bool     `json:"includeactuals"`
	IncludeBudgets bool     `json:"includebudgets"`
}

type ScenarioRequest struct {
	StaticVariables []StaticVariable `json:"static_variables"`
	TallyMessage    []Scenario       `json:"tallymessage"`
}

// -----------------------------------
// Create Scenario Function
// -----------------------------------

func CreateScenario(tallyURL, companyName string, scenarios []Scenario) error {

	// Build Request Body
	requestBody := ScenarioRequest{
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
		TallyMessage: scenarios,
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

	// Set Headers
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

// -----------------------------------
// Scenario Main Function
// -----------------------------------

func ScenarioMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	scenarios := []Scenario{
		{
			Metadata: Metadata{
				Type:   "Budget",
				Action: "create",
				Name:   "Demo Scenario",
			},
			Name:           "Demo Scenario",
			IsScenario:     true,
			IncludeActuals: true,
			IncludeBudgets: false,
		},
	}

	fmt.Println("Creating Scenario in TallyPrime...")
	fmt.Println("===================================")

	err := CreateScenario(tallyURL, companyName, scenarios)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("===================================")
	fmt.Println("Done!")
}
