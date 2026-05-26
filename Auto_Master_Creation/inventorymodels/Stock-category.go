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
// Stock Category Structures
// -----------------------------------

type StockCategory struct {
	Metadata accountingmodels.Metadata `json:"metadata"`
	Name     string                    `json:"name"`
}

type StockCategoryRequest struct {
	StaticVariables []accountingmodels.StaticVariable `json:"static_variables"`
	TallyMessage    []StockCategory                   `json:"tallymessage"`
}

// -----------------------------------
// Create Stock Category Function
// -----------------------------------

func CreateStockCategory(
	tallyURL,
	companyName string,
	stockCategories []StockCategory,
) error {

	requestBody := StockCategoryRequest{
		StaticVariables: []accountingmodels.StaticVariable{
			{
				Name:  "svMstImportFormat",
				Value: "jsonex",
			},
			{
				Name:  "svCurrentCompany",
				Value: companyName,
			},
		},
		TallyMessage: stockCategories,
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
	req, err := http.NewRequest(
		"POST",
		tallyURL,
		bytes.NewBuffer(jsonBody),
	)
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
// Stock Category Main Function
// -----------------------------------

func StockCategoryMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	stockCategories := []StockCategory{
		{
			Metadata: accountingmodels.Metadata{
				Type:   "Stock Category",
				Action: "create",
				Name:   "Food",
			},
			Name: "Food",
		},
	}

	fmt.Println("Creating Stock Category in TallyPrime...")
	fmt.Println("=========================================")

	err := CreateStockCategory(
		tallyURL,
		companyName,
		stockCategories,
	)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("=========================================")
	fmt.Println("Done!")
}
