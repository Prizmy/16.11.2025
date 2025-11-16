package main

import (
	"bytes"
	"fmt"

	"github.com/jung-kurt/gofpdf"
)

type PDFGenerator struct{}

func NewPDFGenerator() *PDFGenerator {
	return &PDFGenerator{}
}

func (p *PDFGenerator) GenerateReport(linkSets []LinkSet) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Report on Internet Resources Status")
	pdf.Ln(15)
	
	for _, linkSet := range linkSets {
		pdf.SetFont("Arial", "B", 12)
		pdf.Cell(40, 10, fmt.Sprintf("Link Set #%d", linkSet.ID))
		pdf.Ln(8)
		
		pdf.SetFont("Arial", "B", 10)
		pdf.Cell(120, 8, "URL")
		pdf.Cell(50, 8, "Status")
		pdf.Ln(6)
		
		pdf.SetFont("Arial", "", 9)
		for _, result := range linkSet.Results {
			pdf.Cell(120, 8, result.URL)
			statusText := "Available"
			if result.Status == "unavailable" {
				statusText = "Not Available"
			}
			pdf.Cell(50, 8, statusText)
			pdf.Ln(6)
		}
		
		pdf.Ln(10)
	}
	
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	
	return buf.Bytes(), nil
}

