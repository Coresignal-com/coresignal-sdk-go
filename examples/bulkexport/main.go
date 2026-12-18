// Bulkexport exports companies with Bulk Collect: it runs an Elasticsearch DSL query and saves every record as one
// JSON line.
//
// Set your API key in the CORESIGNAL_API_KEY environment variable, write the query to a file, such as
// {"match": {"company_name": "Example"}} in query.json, then run, from the root of the module:
//
//	go run ./examples/bulkexport -limit 1000 query.json companies.jsonl
//
// The program starts a Bulk Collect request, waits until its files are ready, downloads them and writes each record
// to the output file as it reads it, so the records never have to fit in memory together. A query that matches no
// company leaves the output file empty. Bulk Collect charges each company it delivers like a full collect, 20 credits,
// so the default 100 companies cost at most 2,000 credits (https://docs.coresignal.com/pricing). A request can deliver
// up to 10,000 companies.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	coresignal "github.com/Coresignal-com/coresignal-sdk-go"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("bulkexport", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Save the records of a Bulk Collect by query as JSON lines.")
		fmt.Fprintln(stderr, "\nUsage: bulkexport [-limit N] QUERY.json OUTPUT.jsonl")
		flags.PrintDefaults()
	}
	limit := flags.Int("limit", 100, "the most companies to collect, up to 10,000, 20 credits each")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 2 {
		fmt.Fprintln(stderr, "give the JSON file with the query and the JSON lines file to write")
		flags.Usage()
		return 2
	}
	input, output := flags.Arg(0), flags.Arg(1)

	query, err := readQuery(input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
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
	writer := bufio.NewWriter(file)
	count, err := export(ctx, client, query, limit, writer)
	nothingMatched := errors.Is(err, coresignal.ErrNoRecords)
	if nothingMatched {
		err = nil
	}
	if err := errors.Join(err, writer.Flush(), file.Close()); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if nothingMatched {
		fmt.Fprintln(stdout, "The query matched no companies.")
		return 0
	}
	fmt.Fprintf(stdout, "Wrote %d companies to %s.\n", count, output)
	return 0
}

func readQuery(name string) (map[string]any, error) {
	content, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.UseNumber()
	var query map[string]any
	if err := decoder.Decode(&query); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return query, nil
}

func export(
	ctx context.Context, client *coresignal.Client, query map[string]any, limit *int, writer io.Writer,
) (int, error) {
	count := 0
	params := &coresignal.IterBulkCollectESDSLParams{Limit: limit}
	for company, err := range client.CompanyMultiSource.IterBulkCollectESDSL(ctx, query, params) {
		if err != nil {
			return count, err
		}
		var line bytes.Buffer
		if err := json.Compact(&line, company.Body); err != nil {
			return count, err
		}
		line.WriteByte('\n')
		if _, err := writer.Write(line.Bytes()); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
