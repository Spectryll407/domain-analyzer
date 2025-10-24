// Package importer reads from a CSV file and returns a sorted (data
// structure of your choice) of email domains along with the number of customers
// with e-mail addresses for each domain. This should be able to be ran from the
// CLI and output the sorted domains to the terminal or to a file. Any errors
// should be logged (or handled). Performance matters (this is only ~3k lines,
// but could be 1m lines or run on a small machine).
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strings"
)

type DomainData struct {
	Domain           string
	CustomerQuantity uint64
}

type CustomerImporter struct {
	path string
}

// NewCustomerImporter returns a new CustomerImporter that reads from file at specified path.
func NewCustomerImporter(path string) *CustomerImporter {
	return &CustomerImporter{
		path: path,
	}
}

// ImportDomainData reads and returns sorted customer domain data from CSV file.
func (ci CustomerImporter) ImportDomainData() ([]DomainData, error) {
	if ci.path == "" {
		return nil, fmt.Errorf("file path is empty")
	}

	file, err := os.Open(ci.path)
	if err != nil {
		return nil, fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	counts := map[string]uint64{}
	line := 0
	emailColIndex := -1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading CSV: %w", err)
		}

		line++
		if len(record) == 0 {
			continue
		}

		if line == 1 {
			for i, field := range record {
				if strings.EqualFold(strings.TrimSpace(field), "email") {
					emailColIndex = i
					break
				}
			}
			if emailColIndex == -1 {
				emailColIndex = len(record) - 1
			}
			continue
		}

		if emailColIndex < 0 || emailColIndex >= len(record) {
			return nil, fmt.Errorf("invalid email column index at line %d", line)
		}

		email := strings.TrimSpace(record[emailColIndex])
		if !strings.Contains(email, "@") {
			log.Printf("skipping invalid email at line %d: %s", line, email)
			continue
		}
		
		parts := strings.Split(email, "@")
		if len(parts) != 2 {
			log.Printf("skipping malformed email at line %d: %s", line, email)
			continue
		}
		
		domain := strings.ToLower(strings.TrimSpace(parts[1]))
		if domain == "" {
			log.Printf("skipping empty domain at line %d", line)
			continue
		}

		counts[domain]++
	}

	if len(counts) == 0 {
		return nil, fmt.Errorf("no valid data found")
	}

	data := make([]DomainData, 0, len(counts))
	for domain, count := range counts {
		data = append(data, DomainData{
			Domain:           domain,
			CustomerQuantity: count,
		})
	}

	sort.Slice(data, func(i, j int) bool {
		return data[i].Domain < data[j].Domain
	})

	return data, nil
}
