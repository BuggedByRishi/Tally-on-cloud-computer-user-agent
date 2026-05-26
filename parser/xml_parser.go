package parser

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"tally-agent/models"
)

// TallyJSONResponse represents the JSON response from Tally Prime API
type TallyJSONResponse struct {
	Status     string                   `json:"status"`
	Data       map[string]interface{}   `json:"data"`
	CmpInfo    map[string]interface{}   `json:"cmp_info"`
	ErrorList  []string                 `json:"error_list"`
	MasterList []map[string]interface{} `json:"master_list"`
}

// ParseLedgers parses the response from Tally (JSON or XML format)
func ParseLedgers(data []byte) ([]models.Ledger, error) {
	var response TallyJSONResponse
	err := json.Unmarshal(data, &response)
	if err != nil {
		// Try XML format as fallback
		return ParseLedgersXML(data)
	}

	// Check if request was successful
	if response.Status != "1" {
		return []models.Ledger{}, fmt.Errorf("tally returned error: %v", response.ErrorList)
	}

	ledgers := []models.Ledger{}

	// Extract ledgers from master_list if available
	if response.MasterList != nil && len(response.MasterList) > 0 {
		for _, master := range response.MasterList {
			if ledgerData, ok := master["ledger"]; ok {
				if ledgerMap, ok := ledgerData.(map[string]interface{}); ok {
					ledger := parseJSONLedger(ledgerMap)
					if ledger.Name != "" {
						ledgers = append(ledgers, ledger)
					}
				}
			}
		}
	}

	return ledgers, nil
}

// parseJSONLedger extracts ledger info from JSON structure
func parseJSONLedger(data map[string]interface{}) models.Ledger {
	ledger := models.Ledger{}

	if name, ok := data["name"].(string); ok {
		ledger.Name = name
	}
	if parent, ok := data["parent"].(string); ok {
		ledger.Parent = parent
	}
	if opening, ok := data["openingbalance"].(interface{}); ok {
		ledger.Opening = fmt.Sprintf("%v", opening)
	}

	return ledger
}

// ParseLedgersXML parses XML format (fallback for legacy support)
func ParseLedgersXML(data []byte) ([]models.Ledger, error) {
	var response models.TallyResponse
	err := xml.Unmarshal(data, &response)
	if err != nil {
		return nil, err
	}
	return response.Ledgers, nil
}
