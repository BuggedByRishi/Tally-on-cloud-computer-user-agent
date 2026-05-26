package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"tally-agent/parser"
	"tally-agent/processor"
	"tally-agent/tally"
)

type Handler struct {
	TallyClient *tally.Client
}

// GetAllAccountants fetches all ledgers/accounts from Tally
func (h *Handler) GetAllAccountants(w http.ResponseWriter, r *http.Request) {
	xmlQuery := tally.GetAllLedgersXML()

	rawXML, err := h.TallyClient.Send(xmlQuery)
	if err != nil {
		http.Error(w, "Failed to reach Tally: "+err.Error(), http.StatusBadGateway)
		return
	}

	ledgers, err := parser.ParseLedgers(rawXML)
	if err != nil {
		http.Error(w, "Failed to parse Tally response: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ledgers)
}

// ProcessChatQuery handles incoming chat requests from the BE server
func (h *Handler) ProcessChatQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var chatReq processor.QueryRequest
	if err := json.Unmarshal(body, &chatReq); err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	xmlQuery := processor.ProcessQuery(chatReq.Query)

	rawXML, err := h.TallyClient.Send(xmlQuery)
	if err != nil {
		response := processor.QueryResult{
			Success: false,
			Message: "Failed to reach Tally: " + err.Error(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(response)
		return
	}

	ledgers, err := parser.ParseLedgers(rawXML)
	if err != nil {
		response := processor.QueryResult{
			Success: false,
			Message: "Failed to parse Tally response: " + err.Error(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := processor.QueryResult{
		Success: true,
		Message: "Query processed successfully",
		Data:    ledgers,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// CreateLedger handles ledger creation requests
func (h *Handler) CreateLedger(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Company        string  `json:"company"`
		Name           string  `json:"name"`
		Parent         string  `json:"parent"`
		OpeningBalance float64 `json:"opening_balance"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.Company == "" || req.Name == "" || req.Parent == "" {
		http.Error(w, "company, name, and parent are required", http.StatusBadRequest)
		return
	}

	result, err := h.TallyClient.CreateLedger(req.Company, req.Name, req.Parent, req.OpeningBalance)
	if err != nil {
		http.Error(w, "Failed to create ledger: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":   "success",
		"response": result,
	})
}
