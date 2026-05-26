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
// Godown Structures
// -----------------------------------

type Godown struct {
	Metadata     GodownMetadata   `json:"metadata"`
	Parent       string           `json:"parent"`
	IsExternal   bool             `json:"isexternal"`
	IsInternal   bool             `json:"isinternal"`
	HasNoSpace   bool             `json:"hasnospace"`
	LanguageName []GodownLanguage `json:"language name"`
}

type GodownMetadata struct {
	Type         string `json:"type"`
	Action       string `json:"action"`
	Name         string `json:"name"`
	ReservedName string `json:"reservedname"`
}

type GodownLanguage struct {
	Name       []interface{} `json:"name"`
	LanguageID string        `json:"language id"`
}

type GodownRequest struct {
	StaticVariables []accountingmodels.StaticVariable `json:"static_variables"`
	TallyMessage    []Godown                          `json:"tallymessage"`
}

// -----------------------------------
// Create Godown Function
// -----------------------------------

func CreateGodown(
	tallyURL,
	companyName string,
	godowns []Godown,
) error {

	requestBody := GodownRequest{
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
		TallyMessage: godowns,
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
// Godown Main Function
// -----------------------------------

func GodownMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	godowns := []Godown{
		{
			Metadata: GodownMetadata{
				Type:         "Godown",
				Action:       "create",
				Name:         "NPAV Warehouse",
				ReservedName: "",
			},

			Parent:     "\u0004 Primary",
			IsExternal: false,
			IsInternal: false,
			HasNoSpace: false,

			LanguageName: []GodownLanguage{
				{
					Name: []interface{}{
						map[string]interface{}{
							"metadata": true,
							"type":     "String",
						},
						"NPAV Warehouse",
					},
					LanguageID: "1033",
				},
			},
		},
	}

	fmt.Println("Creating Godown in TallyPrime...")
	fmt.Println("=================================")

	err := CreateGodown(
		tallyURL,
		companyName,
		godowns,
	)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("=================================")
	fmt.Println("Done!")
}
