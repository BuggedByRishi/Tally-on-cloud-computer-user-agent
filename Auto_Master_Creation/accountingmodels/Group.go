package accountingmodels

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Group struct {
	Metadata Metadata `json:"metadata"`
	Name     string   `json:"name"`
	Parent   string   `json:"parent"`
}

type GroupRequest struct {
	StaticVariables []StaticVariable `json:"static_variables"`
	TallyMessage    []Group          `json:"tallymessage"`
}

func createGroup(tallyURL, companyName, groupName, parentName string) error {
	// Build request body
	requestBody := GroupRequest{
		StaticVariables: []StaticVariable{
			{Name: "svMstImportFormat", Value: "JSONEx"},
			{Name: "svCurrentCompany", Value: companyName},
		},
		TallyMessage: []Group{
			{
				Metadata: Metadata{
					Type:   "Group",
					Action: "create",
					Name:   groupName,
				},
				Name:   groupName,
				Parent: parentName,
			},
		},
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

	// Set headers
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

	// Parse response(Unmarshal) Tally's response into Go
	var tallyResp TallyResponse
	if err := json.Unmarshal(body, &tallyResp); err != nil {
		return fmt.Errorf("error parsing response: %v", err)
	}

	// Checking the results
	result := tallyResp.Data.ImportResult
	if result.Created == 1 {
		fmt.Printf("Group '%s' created successfully under '%s'\n", groupName, parentName)
	} else if result.Ignored == 1 {
		fmt.Printf("Group '%s' already exists\n", groupName)
	} else if result.Errors == 1 {
		fmt.Printf("Error creating group '%s'\n", groupName)
	} else if result.Exceptions == 1 {
		fmt.Printf("Exception creating group '%s' — check dependent masters\n", groupName)
	}

	return nil
}

func GroupMain() {
	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	// Definig groups to be created
	groups := []struct {
		Name   string
		Parent string
	}{
		{"North Zone Debtors", "Sundry Debtors"},
		{"South Zone Debtors", "Sundry Debtors"},
		{"East Zone Debtors", "Sundry Debtors"},
		{"West Zone Debtors", "Sundry Debtors"},
		{"Mumbai Creditors", "Sundry Creditors"},
		{"Delhi Creditors", "Sundry Creditors"},
		{"Pune Creditors", "Sundry Creditors"},
		{"Sales Income", "Sales Accounts"},
		{"Purchase Expenses", "Purchase Accounts"},
		{"Bank HDFC", "Bank Accounts"},
	}

	fmt.Println("Creating Groups in TallyPrime...")
	fmt.Println("================================")

	for _, group := range groups {
		err := createGroup(tallyURL, companyName, group.Name, group.Parent)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}

	fmt.Println("================================")
	fmt.Println("Done!")
}
