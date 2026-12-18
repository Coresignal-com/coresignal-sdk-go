// Listbuilding builds a list of companies: it searches by filters, collects each match and writes the list to a CSV
// file.
//
// Set your API key in the CORESIGNAL_API_KEY environment variable, then run, from the root of the module:
//
//	go run ./examples/listbuilding -country US -industry "Software Development" -max-records 100 companies.csv
//
// The file gets one row per company, with the columns id, company_name, website, industry, hq_country and
// employees_count. The search is free. Each company is one collect request for the Core Company Data bundle, which
// holds every column of the file and costs 10 credits a company, so the default 100 companies cost 1,000 credits
// (https://docs.coresignal.com/pricing). When the run stops early, such as when the account runs out of credits, the
// file keeps the companies collected so far and the program exits with status 1.
//
// A plain rerun searches again and pays again for the companies already written. With -resume-file, the program saves
// where the run ended to that JSON file, and the next run given the same file carries on from there and adds the next
// companies to the output file. The program removes the file once every match was collected.
package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"

	coresignal "github.com/Coresignal-com/coresignal-sdk-go"
)

var columns = []string{"id", "company_name", "website", "industry", "hq_country", "employees_count"}

type collected = coresignal.CollectedRecord[int64, coresignal.MultiSourceCompanyResponseModel]

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("listbuilding", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Build a CSV list of companies from a search by filters.")
		fmt.Fprintln(stderr, "\nUsage: listbuilding -country CODE [flags] OUTPUT.csv")
		flags.PrintDefaults()
	}
	country := flags.String("country", "", "the two-letter code of the headquarters country, such as US (required)")
	industry := flags.String("industry", "", "the industry, such as Software Development")
	maxRecords := flags.Int("max-records", 100, "how many companies to collect, 10 credits each")
	resumeFile := flags.String("resume-file", "",
		"a JSON file that saves where the run ended, so the next run carries on")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *country == "" || flags.NArg() != 1 {
		fmt.Fprintln(stderr, "give -country and one CSV file to write")
		flags.Usage()
		return 2
	}
	output := flags.Arg(0)

	filters := coresignal.MultiSourceCompanyFilters{HQCountryISO2: coresignal.Value(*country)}
	if *industry != "" {
		filters.Industry = coresignal.Value(*industry)
	}
	resume, err := readResume(*resumeFile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	client, err := coresignal.NewClient()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	result, err := client.CompanyMultiSource.SearchFilterAndCollect(ctx, filters, "id", *maxRecords,
		&coresignal.CompanySearchAndCollectParams{Fields: columns, Resume: resume,
			Bundle: []coresignal.MultiSourceCompanyBundle{coresignal.MultiSourceCompanyBundleCoreCompanyData}})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	_, statErr := os.Stat(output)
	adding := resume != nil && statErr == nil
	if err := writeCSV(output, result.Records, adding); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := saveResume(*resumeFile, result.Resume); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	fmt.Fprintf(stdout, "Wrote %d companies to %s.", len(result.Records), output)
	if result.TotalResults != nil {
		fmt.Fprintf(stdout, " The search matched %d.", *result.TotalResults)
	}
	fmt.Fprintln(stdout)
	if result.StoppedBy != nil {
		fmt.Fprintln(stderr, "The run stopped early:", result.StoppedBy)
		return 1
	}
	return 0
}

func readResume(name string) (*coresignal.SearchAndCollectResume, error) {
	if name == "" {
		return nil, nil
	}
	content, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var resume coresignal.SearchAndCollectResume
	if err := json.Unmarshal(content, &resume); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &resume, nil
}

func saveResume(name string, resume *coresignal.SearchAndCollectResume) error {
	if name == "" {
		return nil
	}
	if resume == nil {
		if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	content, err := json.Marshal(resume)
	if err != nil {
		return err
	}
	return os.WriteFile(name, content, 0o644)
}

func writeCSV(name string, records []collected, adding bool) error {
	var rows [][]string
	if !adding {
		rows = append(rows, columns)
	}
	for _, record := range records {
		company := record.Data
		rows = append(rows, []string{
			number(company.ID), text(company.CompanyName), text(company.Website), text(company.Industry),
			text(company.HQCountry), number(company.EmployeesCount),
		})
	}
	mode := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if adding {
		mode = os.O_WRONLY | os.O_APPEND
	}
	file, err := os.OpenFile(name, mode, 0o644)
	if err != nil {
		return err
	}
	return errors.Join(csv.NewWriter(file).WriteAll(rows), file.Close())
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func number(value *int64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatInt(*value, 10)
}
