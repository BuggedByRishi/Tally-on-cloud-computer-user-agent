package inventorymodels

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"tally-master-creator/accountingmodels"
)

// -----------------------------------
// Stock Item Structures
// -----------------------------------

type StockItem struct {
	Metadata      accountingmodels.Metadata `json:"metadata"`
	Name          string                    `json:"name"`
	Parent        string                    `json:"parent"`
	Category      string                    `json:"category"`
	BaseUnits     string                    `json:"baseunits"`
	GSTApplicable string                    `json:"gstapplicable"`
	TypeOfSupply  string                    `json:"typeofsupply"`
}

type StockItemRequest struct {
	StaticVariables []accountingmodels.StaticVariable `json:"static_variables"`
	TallyMessage    []StockItem                       `json:"tallymessage"`
}

// -----------------------------------
// Create Stock Item Function
// -----------------------------------

func CreateStockItem(tallyURL, companyName string, stockItems []StockItem) error {

	requestBody := StockItemRequest{
		StaticVariables: []accountingmodels.StaticVariable{
			{
				Name:  "svMstImportFormat",
				Value: "JSONEx",
			},
			{
				Name:  "svCurrentCompany",
				Value: companyName,
			},
		},
		TallyMessage: stockItems,
	}

	// Convert to JSON
	jsonBody, err := json.MarshalIndent(requestBody, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling request: %v", err)
	}

	// Print Request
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
	var tallyResp accountingmodels.TallyResponse
	if err := json.Unmarshal(body, &tallyResp); err != nil {
		return fmt.Errorf("error parsing response: %v", err)
	}

	// Results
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
// Stock Item Main Function
// -----------------------------------

func StockItemMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	stockItems := []StockItem{
		{
			Metadata: accountingmodels.Metadata{
				Type:   "Stock Item",
				Action: "create",
				Name:   "Tubelight",
			},
			Name:          "Tubelight",
			Parent:        "Electronics",
			Category:      "Electronics",
			BaseUnits:     "Nos",
			GSTApplicable: "Applicable",
			TypeOfSupply:  "Goods",
		},
	}

	fmt.Println("Creating Stock Item in TallyPrime...")
	fmt.Println("=====================================")

	err := CreateStockItem(tallyURL, companyName, stockItems)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("=====================================")
	fmt.Println("Done!")
}
