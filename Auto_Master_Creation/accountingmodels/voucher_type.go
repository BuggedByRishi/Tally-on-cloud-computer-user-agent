package accountingmodels

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Voucher Type Structure
type VoucherType struct {
	Metadata         Metadata `json:"metadata"`
	Name             string   `json:"name"`
	Parent           string   `json:"parent"`
	NumberingMethod  string   `json:"numberingmethod"`
	IsDeemedPositive bool     `json:"isdeemedpositive"`
	IsActive         bool     `json:"isactive"`
}

// Voucher Type Request
type VoucherTypeRequest struct {
	StaticVariables []StaticVariable `json:"static_variables"`
	TallyMessage    []VoucherType    `json:"tallymessage"`
}

func createVoucherTypes(tallyURL, companyName string, voucherTypes []VoucherType) error {

	// Build Request Body
	requestBody := VoucherTypeRequest{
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
		TallyMessage: voucherTypes,
	}

	// Convert to JSON
	jsonBody, err := json.MarshalIndent(requestBody, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling request: %v", err)
	}

	// Print JSON Request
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

func VoucherMain() {

	tallyURL := "http://localhost:9000"
	companyName := "NPAV"

	// Voucher Types
	voucherTypes := []VoucherType{
		{
			Metadata: Metadata{
				Type:   "VoucherType",
				Action: "create",
				Name:   "My Sales Voucher",
			},
			Name:             "My Sales Voucher",
			Parent:           "Sales",
			NumberingMethod:  "Automatic",
			IsDeemedPositive: true,
			IsActive:         true,
		},
		{
			Metadata: Metadata{
				Type:   "VoucherType",
				Action: "create",
				Name:   "My Purchase Voucher",
			},
			Name:             "My Purchase Voucher",
			Parent:           "Purchase",
			NumberingMethod:  "Automatic",
			IsDeemedPositive: false,
			IsActive:         true,
		},
	}

	fmt.Println("Creating Voucher Types in TallyPrime...")
	fmt.Println("========================================")

	err := createVoucherTypes(tallyURL, companyName, voucherTypes)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("========================================")
	fmt.Println("Done!")
}
