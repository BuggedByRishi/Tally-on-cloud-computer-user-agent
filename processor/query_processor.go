package processor

import (
	"strings"
	"tally-agent/tally"
)

// QueryRequest represents the incoming chat request from the browser agent
type QueryRequest struct {
	Query string `json:"query"`
}

// QueryResult represents the response with data from Tally
type QueryResult struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ProcessQuery converts natural language chat query to Tally XML and returns appropriate query
// This acts as the interpreter between user chat and Tally backend
func ProcessQuery(userQuery string) string {
	query := strings.ToLower(strings.TrimSpace(userQuery))

	// Match user queries to Tally queries
	switch {
	case contains(query, "all", "ledger", "account", "accountant"):
		return tally.GetAllLedgersXML()

	case contains(query, "ledger") || contains(query, "account"):
		// Extract account/ledger name if provided
		name := extractName(userQuery)
		if name != "" {
			return tally.GetLedgerByNameXML(name)
		}
		return tally.GetAllLedgersXML()

	case contains(query, "balance"):
		// Could extend to balance queries
		return tally.GetAllLedgersXML()

	default:
		// Default: fetch all accountants for broad queries
		return tally.GetAllLedgersXML()
	}
}

// contains checks if query contains any of the keywords
func contains(query string, keywords ...string) bool {
	for _, keyword := range keywords {
		if strings.Contains(query, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

// extractName tries to extract a ledger/account name from the query
// Simple implementation - can be enhanced with better NLP
func extractName(query string) string {
	// Example: "show ledger John Doe" -> extract "John Doe"
	parts := strings.Fields(query)
	if len(parts) > 2 {
		// Join words after the verb (simple heuristic)
		return strings.Join(parts[2:], " ")
	}
	return ""
}
