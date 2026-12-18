package coresignal_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"time"

	coresignal "github.com/Coresignal-com/coresignal-sdk-go"
)

// ExampleNewClient creates a client that waits up to 30 seconds at each step of a request and retries a request up to
// 5 times. Printing the client shows its settings and never its API key.
func ExampleNewClient() {
	client, err := coresignal.NewClient(coresignal.WithAPIKey("your-api-key"),
		coresignal.WithTimeout(30*time.Second), coresignal.WithMaxRetries(5))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client)
	// Output: coresignal.Client{baseURL: "https://api.coresignal.com", timeout: 30s, maxRetries: 5}
}

// ExampleCompanyMultiSource collects one company by its shorthand name, then searches US software companies by
// filters and collects the full records of the 10 most recently updated ones. The client reads the API key from the
// CORESIGNAL_API_KEY environment variable.
func ExampleCompanyMultiSource() {
	ctx := context.Background()
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	companies := client.CompanyMultiSource

	company, err := companies.Collect(ctx, "example-inc",
		&coresignal.CompanyCollectParams{Fields: []string{"id", "company_name", "website"}})
	if err != nil {
		log.Fatal(err)
	}
	if company.Data.CompanyName != nil {
		fmt.Println(*company.Data.CompanyName)
	}

	filters := coresignal.MultiSourceCompanyFilters{
		HQCountryISO2: coresignal.Value("US"),
		Industry:      coresignal.Value("Software Development"),
	}
	result, err := companies.SearchFilterAndCollect(ctx, filters, "last_updated", 10, nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, record := range result.Records {
		if record.Data.CompanyName != nil {
			fmt.Println(record.ID, *record.Data.CompanyName)
		}
	}
	if result.StoppedBy != nil {
		fmt.Println("stopped early:", result.StoppedBy)
	}
}

// ExampleEmployeeMultiSource finds one employee by a profile URL, then goes through the IDs of the first 100 data
// engineers an Elasticsearch DSL query matches, page by page.
func ExampleEmployeeMultiSource() {
	ctx := context.Background()
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	employees := client.EmployeeMultiSource

	employee, err := employees.EnrichBySocialURL(ctx, "https://www.example.com/in/jane-doe", nil)
	if err != nil {
		log.Fatal(err)
	}
	if employee.Data.FullName != nil {
		fmt.Println(*employee.Data.FullName)
	}

	query := map[string]any{"match_phrase": map[string]any{"active_experience_title": "data engineer"}}
	found := 0
	for id, err := range employees.IterSearchESDSL(ctx, query, nil) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(id)
		if found++; found == 100 {
			break
		}
	}
}

// ExampleJobMultiSource searches product manager jobs, then collects the records of the first 10 matches, and prints
// the ID of each job that could not be collected with its error.
func ExampleJobMultiSource() {
	ctx := context.Background()
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	jobs := client.JobMultiSource

	query := map[string]any{"match_phrase": map[string]any{"title": "product manager"}}
	page, err := jobs.SearchESDSL(ctx, query, &coresignal.SearchESDSLParams{ItemsPerPage: new(10)})
	if err != nil {
		log.Fatal(err)
	}
	result, err := jobs.CollectManyByID(ctx, page.Data,
		&coresignal.JobCollectManyParams{Fields: []string{"id", "title", "company_name"}})
	if err != nil {
		log.Fatal(err)
	}
	for _, record := range result.Records {
		if record.Data.Title != nil {
			fmt.Println(record.ID, *record.Data.Title)
		}
	}
	for id, err := range result.Errors {
		fmt.Println(id, err)
	}
	if len(result.NotCollected) > 0 {
		fmt.Println("not tried after the run stopped:", result.NotCollected)
	}
}

// ExampleCompanyPost searches the company posts about hiring published since the start of 2026, then collects the
// first 10 of them. The search returns the post IDs as strings, which CollectMany takes as they are.
func ExampleCompanyPost() {
	ctx := context.Background()
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	posts := client.CompanyPost

	filters := coresignal.PostCompanyFilters{
		ArticleBody:      coresignal.Value("hiring"),
		DatePublishedGte: coresignal.Value("2026-01-01"),
	}
	page, err := posts.SearchFilter(ctx, filters, &coresignal.SearchFilterParams{ItemsPerPage: new(10)})
	if err != nil {
		log.Fatal(err)
	}
	result, err := posts.CollectMany(ctx, page.Data,
		&coresignal.PostCollectManyParams{Fields: []string{"id", "company_name", "article_body"}})
	if err != nil {
		log.Fatal(err)
	}
	for _, record := range result.Records {
		if record.Data.CompanyName != nil && record.Data.ArticleBody != nil {
			fmt.Println(record.ID, *record.Data.CompanyName, *record.Data.ArticleBody)
		}
	}
	for postID, err := range result.Errors {
		fmt.Println(postID, err)
	}
}

// ExampleEmployeePost collects one employee post by its ID, then goes through the IDs of the first 100 posts an
// Elasticsearch DSL query matches, page by page.
func ExampleEmployeePost() {
	ctx := context.Background()
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	posts := client.EmployeePost

	post, err := posts.Collect(ctx, "7535547851901280123", nil)
	if err != nil {
		log.Fatal(err)
	}
	if post.Data.AuthorName != nil {
		fmt.Println(*post.Data.AuthorName)
	}

	query := map[string]any{"match": map[string]any{"article_body": "product launch"}}
	found := 0
	for postID, err := range posts.IterSearchESDSL(ctx, query, nil) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(postID)
		if found++; found == 100 {
			break
		}
	}
}

// ExampleDataRequests starts a Bulk Collect request for three companies, waits until the API has prepared its files,
// and saves each file, gzip-compressed JSON, in the current folder.
func ExampleDataRequests() {
	ctx := context.Background()
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	started, err := client.CompanyMultiSource.BulkCollectIDs(ctx, []int64{12345, 12346, 12347}, nil)
	if err != nil {
		log.Fatal(err)
	}
	if started.Data.RequestID == nil {
		log.Fatal("the API returned no request ID")
	}
	requestID := *started.Data.RequestID

	files, err := client.DataRequests.WaitForFiles(ctx, requestID, nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range files {
		file, err := os.Create(path.Base(name))
		if err != nil {
			log.Fatal(err)
		}
		err = client.DataRequests.Download(ctx, requestID, name, file)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			log.Fatal(err)
		}
	}
}

// ExampleAPIError tells a record that does not exist from an account without enough credits, and from any other
// error status of the API.
func ExampleAPIError() {
	ctx := context.Background()
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	_, err = client.CompanyMultiSource.CollectByID(ctx, 12345, nil)
	if _, notFound := errors.AsType[*coresignal.NotFoundError](err); notFound {
		fmt.Println("No such company")
	} else if noCredits, ok := errors.AsType[*coresignal.PaymentRequiredError](err); ok {
		fmt.Println("Not enough credits:", noCredits.Message)
	} else if failed, ok := errors.AsType[*coresignal.APIError](err); ok {
		fmt.Println(failed.StatusCode, failed.Message)
	} else if err != nil {
		log.Fatal(err)
	}
}

// ExampleAgenticSearch_GetQueryByNLQuery turns a prompt into a query, prints how many companies it matches, and
// collects the first 100 of them with SearchAndCollect. When the account runs out of credits halfway, the run stops
// with a *PaymentRequiredError and keeps what it collected. Passing its Resume to SearchAndCollect, after credits are
// added, carries on from where it stopped without collecting any record twice; Resume can also be saved as JSON for a
// later run. The example resumes at once, and says so when a run still stops early.
func ExampleAgenticSearch_GetQueryByNLQuery() {
	ctx := context.Background()
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	found, err := client.AgenticSearch.GetQueryByNLQuery(ctx,
		"Software companies in Germany with more than 200 employees",
		&coresignal.GetQueryByNLQueryParams{Entity: coresignal.AgenticSearchCompany})
	if err != nil {
		log.Fatal(err)
	}
	if found.TotalResults != nil {
		fmt.Println("matching companies:", *found.TotalResults)
	}

	const maxRecords = 100
	result, err := client.CompanyMultiSource.SearchAndCollect(ctx, found.Query, found.Sort, maxRecords, nil)
	if err != nil {
		log.Fatal(err)
	}
	records := result.Records
	if _, noCredits := errors.AsType[*coresignal.PaymentRequiredError](result.StoppedBy); noCredits {
		rest, err := client.CompanyMultiSource.SearchAndCollect(ctx, found.Query, found.Sort,
			maxRecords-len(records), &coresignal.CompanySearchAndCollectParams{Resume: result.Resume})
		if err != nil {
			log.Fatal(err)
		}
		records = append(records, rest.Records...)
		result = rest
	}
	if result.StoppedBy != nil {
		fmt.Println("stopped early:", result.StoppedBy)
	}

	for _, record := range records {
		if record.Data.CompanyName != nil {
			fmt.Println(record.ID, *record.Data.CompanyName)
		}
	}
}
