# API Endpoints Reference

## Production Endpoints

### 1. Chat Endpoint (Main - for Browser Agent)
**Endpoint**: `POST /chat`

**Purpose**: Processes natural language queries from browser agent and returns Tally data

**Request**:
```json
{
  "query": "show all ledgers"
}
```

**Response (Success)**:
```json
{
  "success": true,
  "message": "Query processed successfully",
  "data": [
    {
      "name": "John Doe",
      "parent": "Sundry Debtors",
      "openingbalance": "50000"
    },
    {
      "name": "Jane Smith",
      "parent": "Sundry Creditors",
      "openingbalance": "30000"
    }
  ]
}
```

**Response (Error)**:
```json
{
  "success": false,
  "message": "Failed to reach Tally: connection refused",
  "data": null
}
```

---

### 2. Direct Accountants Query
**Endpoint**: `GET /accountants`

**Purpose**: Direct query to Tally (bypasses chat processor)

**Response**:
```json
[
  {
    "name": "John Doe",
    "parent": "Sundry Debtors",
    "openingbalance": "50000"
  }
]
```

---

## Query Examples Supported by Chat Processor

### Example 1: Basic Query
```bash
curl -X POST http://localhost:8080/chat \
  -H "Content-Type: application/json" \
  -d '{"query": "show all ledgers"}'
```

### Example 2: Specific Ledger
```bash
curl -X POST http://localhost:8080/chat \
  -H "Content-Type: application/json" \
  -d '{"query": "show ledger John Doe"}'
```

### Example 3: Balance Query
```bash
curl -X POST http://localhost:8080/chat \
  -H "Content-Type: application/json" \
  -d '{"query": "what is the balance of John Doe"}'
```

### Example 4: Account Query
```bash
curl -X POST http://localhost:8080/chat \
  -H "Content-Type: application/json" \
  -d '{"query": "show all accounts"}'
```

---

## How Query Processor Works

The `processor.ProcessQuery()` function matches user queries to Tally operations:

### Keyword Matching Logic:
- **"ledger" | "account" | "accountant"** → Gets all ledgers OR specific ledger (if name provided)
- **"balance"** → Fetches ledger with opening balance info
- **Default** → Fetches all ledgers

### Enhancement Opportunities:
1. Add date range support: `"ledger journal for Jan 2024"`
2. Add transaction queries: `"recent transactions of John Doe"`
3. Add filter support: `"all creditor accounts"`
4. Add report queries: `"trial balance" | "balance sheet"`

---

## Integration with Browser Agent

Your architecture:
1. Browser agent sends natural language query via AJAX/websocket
2. BE server forwards to `/chat` endpoint
3. GO application processes and returns structured data
4. BE server acknowledges back to Proxmax/Guac/Tally systems
5. Browser displays results to user

---

## Development Workflow

1. **Test with curl**: Verify endpoints respond correctly
2. **Extend Query Processor**: Add new query patterns as needed
3. **Add More Tally Queries**: Create new XML query builders in `tally/queries.go`
4. **Update Models**: Extend data structures in `models/accountant.go`
5. **Deploy**: Generate executable for production use
