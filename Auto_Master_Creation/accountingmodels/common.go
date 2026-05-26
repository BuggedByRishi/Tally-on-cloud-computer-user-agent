package accountingmodels

// Common request structures

type StaticVariable struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Metadata struct {
	Type   string `json:"type"`
	Action string `json:"action"`
	Name   string `json:"name"`
}

// Common response structures

type ImportResult struct {
	Created    int `json:"created"`
	Altered    int `json:"altered"`
	Deleted    int `json:"deleted"`
	Errors     int `json:"errors"`
	Exceptions int `json:"exceptions"`
	Ignored    int `json:"ignored"`
}

type ResponseData struct {
	ImportResult ImportResult `json:"import_result"`
}

type TallyResponse struct {
	Status string       `json:"status"`
	Data   ResponseData `json:"data"`
}
