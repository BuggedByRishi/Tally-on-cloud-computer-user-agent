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
// Unit Structures
// -----------------------------------

type Unit struct {
	Metadata     UnitMetadata   `json:"metadata"`
	Name         string         `json:"name"`
	IsSimpleUnit bool           `json:"issimpleunit"`
	FormalName   string         `json:"formalname"`
	LanguageName []UnitLanguage `json:"language name"`
}

type UnitMetadata struct {
	Type         string `json:"type"`
	Name         string `json:"name"`
	ReservedName string `json:"reservedname"`
}

type UnitLanguage struct {
	Name       []interface{} `json:"name"`
	LanguageID string        `json:"language id"`
}

type UnitRequest struct {
	StaticVariables []accountingmodels.StaticVariable `json:"static_variables"`
	TallyMessage    []Unit                            `json:"tallymessage"`
}

// -----------------------------------
// Create Unit Function
// -----------------------------------

func CreateUnit(
	tallyURL,
	companyName string,
	units []Unit,
) error {

	requestBody := UnitRequest{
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
		TallyMessage: units,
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
// Unit Main Function
// -----------------------------------

func UnitMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	units := []Unit{
		{
			Metadata: UnitMetadata{
				Type:         "Unit",
				Name:         "Boxes",
				ReservedName: "",
			},
			Name:         "Boxes",
			IsSimpleUnit: true,
			FormalName:   "Boxes",

			LanguageName: []UnitLanguage{
				{
					Name: []interface{}{
						map[string]interface{}{
							"metadata": true,
							"type":     "String",
						},
						"Boxes",
					},
					LanguageID: "1033",
				},
			},
		},
	}

	fmt.Println("Creating Unit in TallyPrime...")
	fmt.Println("================================")

	err := CreateUnit(
		tallyURL,
		companyName,
		units,
	)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("================================")
	fmt.Println("Done!")
}
