package tally

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	TallyURL string
	HTTP     *http.Client
}

func NewClient(tallyURL string) *Client {
	return &Client{
		TallyURL: tallyURL,
		HTTP:     &http.Client{},
	}
}

// Send sends a JSON payload to Tally Prime and returns the raw response
func (c *Client) Send(payload string) ([]byte, error) {
	req, err := http.NewRequest("POST", c.TallyURL, bytes.NewBufferString(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("version", "1")
	req.Header.Set("tallyrequest", "Import")
	req.Header.Set("type", "Data")
	req.Header.Set("id", "All Masters")
	req.Header.Set("detailed-response", "Yes")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach Tally: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	return body, nil
}

// CreateLedger creates a new ledger in TallyPrime using XML
func (c *Client) CreateLedger(company, name, parent string, openingBalance float64) (string, error) {
	xmlBody := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<ENVELOPE>
  <HEADER>
    <TALLYREQUEST>Import Data</TALLYREQUEST>
  </HEADER>
  <BODY>
    <IMPORTDATA>
      <REQUESTDESC>
        <REPORTNAME>All Masters</REPORTNAME>
        <STATICVARIABLES>
          <SVCURRENTCOMPANY>%s</SVCURRENTCOMPANY>
        </STATICVARIABLES>
      </REQUESTDESC>
      <REQUESTDATA>
        <TALLYMESSAGE xmlns:UDF="TallyUDF">
          <LEDGER NAME="%s" Action="Create">
            <NAME>%s</NAME>
            <PARENT>%s</PARENT>
            <OPENINGBALANCE>%.2f</OPENINGBALANCE>
          </LEDGER>
        </TALLYMESSAGE>
      </REQUESTDATA>
    </IMPORTDATA>
  </BODY>
</ENVELOPE>`, company, name, name, parent, openingBalance)

	// Use http.NewRequest so we can set Content-Type to text/xml
	req, err := http.NewRequest("POST", c.TallyURL, bytes.NewBufferString(xmlBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "text/xml")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %w", err)
	}

	return string(body), nil
}
