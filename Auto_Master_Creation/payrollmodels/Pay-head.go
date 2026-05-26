package payrollmodels

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"tally-master-creator/accountingmodels"
)

// -----------------------------------
// Pay Head Structures
// -----------------------------------

type PayHead struct {
	Metadata        accountingmodels.Metadata `json:"metadata"`
	Name            string                    `json:"name"`
	Parent          string                    `json:"parent"`
	PayHeadType     string                    `json:"payheadtype"`
	IncomeType      string                    `json:"incometype"`
	AffectsNetPay   bool                      `json:"affectsnetpay"`
	UseForGratuity  bool                      `json:"useforgratuity"`
	CalculationType string                    `json:"calculationtype"`
	ForPayroll      bool                      `json:"forpayroll"`
}

type PayHeadRequest struct {
	StaticVariables []accountingmodels.StaticVariable `json:"static_variables"`
	TallyMessage    []PayHead                         `json:"tallymessage"`
}

// -----------------------------------
// Create Pay Head Function
// -----------------------------------

func CreatePayHead(
	tallyURL,
	companyName string,
	payHeads []PayHead,
) error {

	requestBody := PayHeadRequest{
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
		TallyMessage: payHeads,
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
// Pay Head Main Function
// -----------------------------------

func PayHeadMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	payHeads := []PayHead{
		{
			Metadata: accountingmodels.Metadata{
				Type:   "Ledger",
				Action: "create",
				Name:   "Regular Pay",
			},

			Name:            "Regular Pay",
			Parent:          "Direct Expenses",
			PayHeadType:     "Earnings for Employees",
			IncomeType:      "Fixed",
			AffectsNetPay:   true,
			UseForGratuity:  false,
			CalculationType: "As User Defined Value",
			ForPayroll:      true,
		},
	}

	fmt.Println("Creating Pay Head in TallyPrime...")
	fmt.Println("==================================")

	err := CreatePayHead(
		tallyURL,
		companyName,
		payHeads,
	)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("==================================")
	fmt.Println("Done!")
}
