package exporter

import (
	"encoding/csv"
	"fmt"
	"importer/importer"
	"io"
	"strconv"
)

type CustomerExporter struct {
	output io.Writer
}

// NewCustomerExporter returns a new CustomerExporter that writes customer
// domain data to specified file.
func NewCustomerExporter(output io.Writer) *CustomerExporter {
	return &CustomerExporter{
		output: output,
	}
}

// ExportData writes sorted customer domain data to a CSV file. If file already
// exists, it should be truncated.
func (ex CustomerExporter) ExportData(data []importer.DomainData) error {
	if ex.output == nil {
		return fmt.Errorf("no output writer provided")
	}

	if data == nil || len(data) == 0 {
		return fmt.Errorf("no data to export")
	}

	writer := csv.NewWriter(ex.output)
	defer writer.Flush()

	if err := writer.Write([]string{"domain", "customer_quantity"}); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	for _, d := range data {
		record := []string{d.Domain, strconv.FormatUint(d.CustomerQuantity, 10)}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	if err := writer.Error(); err != nil {
		return fmt.Errorf("error flushing writer: %w", err)
	}

	return nil
}
