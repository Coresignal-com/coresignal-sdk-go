// Csvenrichment enriches a CSV file of company websites: it looks up each website and writes a new CSV file with the
// company's data.
//
// Set your API key in the CORESIGNAL_API_KEY environment variable, then run, from the root of the module:
//
//	go run ./examples/csvenrichment websites.csv enriched.csv
//
// The input file needs a website column; a file saved by Excel as CSV UTF-8 works too. The output file keeps every
// input column and adds the columns company_name, industry, hq_country and employees_count. Each different website is
// one enrich request for the Core Company Data bundle, which holds those columns: a company found costs 10 credits,
// and a website that matches no company costs nothing (https://docs.coresignal.com/pricing). A website on several rows
// is looked up once. When a company is found, its data fills those columns, replacing any value the input had in them.
// A row keeps its input values and gets no company data when it has no website, when its website matches no company or
// more than one, or when the API does not accept it.
//
// Any other error, such as running out of credits, stops the lookups: the program still writes every row, prints the
// row where it stopped and exits with status 1. From that row on, a row gets company data only when its website was
// found before the stop. A rerun pays again for the rows already enriched, so run it on the rows from that one on.
package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	coresignal "github.com/Coresignal-com/coresignal-sdk-go"
)

const moreThanOneCompany = http.StatusConflict

var addedColumns = []string{"company_name", "industry", "hq_country", "employees_count"}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("csvenrichment", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Add company data to a CSV file of company websites.")
		fmt.Fprintln(stderr, "\nUsage: csvenrichment INPUT.csv OUTPUT.csv")
		fmt.Fprintln(stderr, "\nINPUT.csv needs a website column.")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 2 {
		fmt.Fprintln(stderr, "give the CSV file to read and the CSV file to write")
		flags.Usage()
		return 2
	}
	input, output := flags.Arg(0), flags.Arg(1)

	header, rows, err := readInput(input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	website := slices.Index(header, "website")
	if website < 0 {
		fmt.Fprintf(stderr, "%s has no website column\n", input)
		return 2
	}
	columns := slices.Clone(header)
	for _, column := range addedColumns {
		if !slices.Contains(columns, column) {
			columns = append(columns, column)
		}
	}

	client, err := coresignal.NewClient()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	file, err := os.Create(output)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	writer := csv.NewWriter(file)
	found, stopped, err := enrichRows(ctx, client, writer, columns, rows, website)
	writer.Flush()
	if err := errors.Join(err, writer.Error(), file.Close()); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "Found %d of %d companies. Wrote %s.\n", found, len(rows), output)
	if stopped != "" {
		fmt.Fprintln(stderr, stopped)
		return 1
	}
	return 0
}

func readInput(name string) ([]string, [][]string, error) {
	content, err := os.ReadFile(name)
	if err != nil {
		return nil, nil, err
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(content, []byte("\xef\xbb\xbf"))))
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil || len(records) == 0 {
		return nil, nil, err
	}
	header, rows := records[0], records[1:]
	for index, row := range rows {
		fitted := make([]string, len(header))
		copy(fitted, row)
		rows[index] = fitted
	}
	return header, rows, nil
}

func enrichRows(
	ctx context.Context, client *coresignal.Client, writer *csv.Writer, columns []string, rows [][]string,
	website int,
) (int, string, error) {
	if err := writer.Write(columns); err != nil {
		return 0, "", err
	}
	found := 0
	stopped := ""
	lookedUp := map[string]map[string]string{}
	for index, row := range rows {
		site := strings.TrimSpace(row[website])
		if _, done := lookedUp[site]; site != "" && stopped == "" && !done {
			company, err := enrich(ctx, client, site)
			if err != nil {
				stopped = fmt.Sprintf("The lookups stopped at row %d of %d, %s: %v", index+1, len(rows), site, err)
			} else {
				lookedUp[site] = company
			}
		}
		cells := make([]string, len(columns))
		copy(cells, row)
		if company := lookedUp[site]; company != nil {
			found++
			for _, column := range addedColumns {
				cells[slices.Index(columns, column)] = company[column]
			}
		}
		if err := writer.Write(cells); err != nil {
			return found, stopped, err
		}
	}
	return found, stopped, nil
}

func enrich(ctx context.Context, client *coresignal.Client, website string) (map[string]string, error) {
	response, err := client.CompanyMultiSource.EnrichByWebsite(ctx, website,
		&coresignal.CompanyCollectParams{Fields: addedColumns, Bundle: []coresignal.MultiSourceCompanyBundle{
			coresignal.MultiSourceCompanyBundleCoreCompanyData,
		}})
	if err != nil {
		if skipsRow(err) {
			return nil, nil
		}
		return nil, err
	}
	company := response.Data
	return map[string]string{
		"company_name":    text(company.CompanyName),
		"industry":        text(company.Industry),
		"hq_country":      text(company.HQCountry),
		"employees_count": number(company.EmployeesCount),
	}, nil
}

func skipsRow(err error) bool {
	_, notFound := errors.AsType[*coresignal.NotFoundError](err)
	_, notAccepted := errors.AsType[*coresignal.RequestValidationError](err)
	status, fromAPI := errors.AsType[*coresignal.APIError](err)
	return notFound || notAccepted || (fromAPI && status.StatusCode == moreThanOneCompany)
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
