package models

import "encoding/xml"

// TallyResponse is the top-level XML wrapper from Tally
type TallyResponse struct {
	XMLName xml.Name `xml:"ENVELOPE"`
	Ledgers []Ledger `xml:"BODY>DATA>TALLYMESSAGE>LEDGER"`
}

type Ledger struct {
	Name    string `xml:"NAME,attr"`
	Parent  string `xml:"PARENT"`
	Opening string `xml:"OPENINGBALANCE"`
}
