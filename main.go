package main

import (
	"flag"
	"fmt"
	"importer/exporter"
	"importer/importer"
	"log"
	"os"
)

type Options struct {
	path    string
	outFile string
}

// readOptions parses CLI flags and returns the options.
func readOptions() *Options {
	opts := &Options{}
	flag.StringVar(&opts.path, "path", "", "Path to the input CSV file (required)")
	flag.StringVar(&opts.outFile, "out", "", "Optional path to output CSV file")
	flag.Parse()
	return opts
}

func main() {
	opts := readOptions()

	if opts.path == "" {
		log.Fatal("Error: please provide --path to the input CSV file")
	}

	importerObj := importer.NewCustomerImporter(opts.path)
	data, err := importerObj.ImportDomainData()
	if err != nil {
		log.Fatalf("failed to import data: %v", err)
	}

	if opts.outFile != "" {
		file, err := os.Create(opts.outFile)
		if err != nil {
			log.Fatalf("failed to create output file: %v", err)
		}
		defer file.Close()

		exporterObj := exporter.NewCustomerExporter(file)
		if err := exporterObj.ExportData(data); err != nil {
			log.Fatalf("failed to export data: %v", err)
		}
		fmt.Printf("Data exported successfully to %s\n", opts.outFile)
	} else {
		fmt.Println("domain,customer_quantity")
		for _, d := range data {
			fmt.Printf("%s,%d\n", d.Domain, d.CustomerQuantity)
		}
	}
}
