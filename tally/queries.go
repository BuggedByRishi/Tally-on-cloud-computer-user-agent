package tally

import "encoding/json"

// GetAllLedgersJSON returns a JSON query to fetch all ledgers for a company
func GetAllLedgersJSON(companyName string) string {
	payload := map[string]interface{}{
		"stat_vars_list": map[string]interface{}{
			"static_variables": map[string]interface{}{
				"svMstImportFormat": "JSONEx",
				"svCurrentCompany":  companyName,
			},
		},
		"tallymessage": []interface{}{},
	}
	data, _ := json.Marshal(payload)
	return string(data)
}

// GetLedgerByNameJSON fetches a specific ledger by name
func GetLedgerByNameJSON(companyName, ledgerName string) string {
	payload := map[string]interface{}{
		"stat_vars_list": map[string]interface{}{
			"static_variables": map[string]interface{}{
				"svMstImportFormat": "JSONEx",
				"svCurrentCompany":  companyName,
				"svLedgerName":      ledgerName,
			},
		},
		"tallymessage": []interface{}{},
	}
	data, _ := json.Marshal(payload)
	return string(data)
}

// Legacy XML methods (keeping for backward compatibility)
// GetAllLedgersXML returns the XML query to fetch all ledgers (accountants/accounts)
func GetAllLedgersXML() string {
	// Redirect to JSON format
	return GetAllLedgersJSON("Rishi Enterprises")
}

// GetLedgerByNameXML fetches a specific ledger by name
func GetLedgerByNameXML(name string) string {
	// Redirect to JSON format
	return GetLedgerByNameJSON("Rishi Enterprises", name)
}
