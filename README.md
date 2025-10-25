# 🧩 Domain Analyzer (Interview Task)

This project implements a Go CLI application that reads customer data from a CSV file and returns a **sorted list of unique email domains** along with the number of customers associated with each domain.

The solution focuses on **clarity**, **robust error handling**, and **performance** for large input files (potentially up to 1M+ rows).

---

## 📋 Task Summary (Original Requirements)

> Package `customerimporter` reads from a CSV file and returns a sorted (data structure of your choice) of email domains along with the number of customers with e-mail addresses for each domain.  
>
> - Initialise a new git repository and commit your changes.  
> - Fix/Extend the project so that it runs from the CLI and outputs the sorted domains to the terminal or to a file.  
> - Any errors should be logged and handled.  
> - Tests should pass.  
> - Performance matters (this is only ~3k lines, but could be 1M lines or run on a small machine).  
> - You are free to refactor/create anything that demonstrates how you build code.  

---

## 🚀 Solution Overview

### ✅ Features Implemented

| Requirement | Implementation |
|--------------|----------------|
| **Run from CLI** | Added flag-based CLI (`--path`, `--out`) in `main.go`. |
| **Output to terminal or file** | Prints to console by default, or exports to CSV if `--out` is provided. |
| **Error handling** | All errors logged via `log` package; invalid rows are skipped gracefully. |
| **Performance** | Streamed CSV reading; O(1) domain counting; low memory footprint. |
| **Unit tests** | Provided tests for both importer and exporter pass successfully. |
| **Extensibility** | Modular design — `importer`, `exporter`, and `main` packages separated cleanly. |

---

## 🧱 Project Structure

```

.
├── importer/
│   ├── importer.go          # Reads and parses CSV, counts domains
│   ├── importer_test.go     # Unit tests and benchmarks
│
├── exporter/
│   ├── exporter.go          # Writes domain data to CSV
│   ├── exporter_test.go     # Unit tests and benchmarks
│
├── main.go                  # CLI entry point
├── customers.csv            # Example input file
├── test_output.csv          # Example output
└── README.md

````

---

## ⚙️ Usage

### 1️⃣ Print sorted results to terminal
```bash
go run . --path=customers.csv
````

Output:

```
domain,customer_quantity
360.cn,1
acquirethisname.com,1
blogtalkradio.com,1
...
```

### 2️⃣ Export results to a CSV file

```bash
go run . --path=customers.csv --out=test_output.csv
```

Console:

```
✅ Data exported successfully to test_output.csv
```

---

## 🧪 Tests

Run all tests and benchmarks:

```bash
go test ./... -v
go test ./importer -bench .
go test ./exporter -bench .
```

✅ Expected results:

* All tests pass.
* Benchmark runs efficiently with minimal allocations.

---

## ⚡ Performance Notes

* Uses **streaming read** (`encoding/csv.Reader`) — no full file in memory.
* Aggregates with a **map[string]uint64** for O(1) insertions.
* Only sorts final slice of **unique domains** (usually a few thousand).
* Easily handles **1M+ rows** within seconds on a typical laptop.

---

## 🧩 Error Handling Strategy

| Scenario                   | Behavior                    |
| -------------------------- | --------------------------- |
| Empty file path            | Returns clear error message |
| Missing or unreadable file | Logs descriptive error      |
| Invalid email format       | Logs warning and skips row  |
| Empty or malformed domain  | Skips safely                |
| No valid data found        | Returns explicit error      |
| Write failure              | Logged and exits gracefully |

---

## 📦 Example Output File

`test_output.csv`

```csv
domain,customer_quantity
360.cn,1
acquirethisname.com,1
blogtalkradio.com,1
chicagotribune.com,1
cnet.com,1
...
```

---

## 🛠️ Technical Stack

* **Language:** Go 1.22+
* **Core Packages:** `encoding/csv`, `sort`, `flag`, `log`, `os`
* **Testing:** Go standard `testing` framework

---
