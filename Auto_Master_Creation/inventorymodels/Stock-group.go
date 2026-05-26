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
// Stock Group Structures
// -----------------------------------

type StockGroup struct {
	Metadata     StockGroupMetadata `json:"metadata"`
	Parent       string             `json:"parent"`
	IsAddable    bool               `json:"isaddable"`
	LanguageName []LanguageName     `json:"language name"`
}

type StockGroupMetadata struct {
	Type         string `json:"type"`
	Action       string `json:"action"`
	Name         string `json:"name"`
	ReservedName string `json:"reservedname"`
}

type LanguageName struct {
	Name       []interface{} `json:"name"`
	LanguageID string        `json:"language id"`
}

type StockGroupRequest struct {
	StaticVariables []accountingmodels.StaticVariable `json:"static_variables"`
	TallyMessage    []StockGroup                      `json:"tallymessage"`
}

// -----------------------------------
// Create Stock Group Function
// -----------------------------------

func CreateStockGroup(tallyURL, companyName string, stockGroups []StockGroup) error {

	requestBody := StockGroupRequest{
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
		TallyMessage: stockGroups,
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
// Stock Group Main Function
// -----------------------------------

func StockGroupMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	stockGroups := []StockGroup{
		{
			Metadata: StockGroupMetadata{
				Type:         "StockGroup",
				Action:       "create",
				Name:         "NPAV Products",
				ReservedName: "",
			},
			Parent:    "\u0004 Primary",
			IsAddable: true,

			LanguageName: []LanguageName{
				{
					Name: []interface{}{
						map[string]interface{}{
							"metadata": true,
							"type":     "String",
						},
						"NPAV Products",
					},
					LanguageID: "1033",
				},
			},
		},
	}

	fmt.Println("Creating Stock Group in TallyPrime...")
	fmt.Println("======================================")

	err := CreateStockGroup(tallyURL, companyName, stockGroups)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("======================================")
	fmt.Println("Done!")
}
