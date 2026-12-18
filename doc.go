// Package coresignal is the official Go client for the [Coresignal API]: multi-source company, employee and jobs data,
// company and employee posts, and Agentic Search.
//
// Create one [Client] with [NewClient] and reuse it: it keeps a pool of open connections and is safe for concurrent
// use. The API key comes from [WithAPIKey] or the CORESIGNAL_API_KEY environment variable:
//
//	client, err := coresignal.NewClient()
//	if err != nil {
//		log.Fatal(err)
//	}
//	company, err := client.CompanyMultiSource.Collect(ctx, "example-inc", nil)
//
// Each dataset has its own group on the client, Client.CompanyMultiSource, Client.EmployeeMultiSource,
// Client.JobMultiSource, Client.CompanyPost and Client.EmployeePost, with one function per endpoint and helpers on
// top: the Iter functions page through a search in a range loop, CollectManyByID and CollectMany collect many records,
// and SearchAndCollect searches and collects in one call. Client.DataRequests gets the files of a Bulk Collect request,
// and Client.AgenticSearch turns a prompt into a query.
//
// Every function that sends a request takes a [context.Context] first and its [RequestOption] values last, such as
// [WithTimeout] and [WithMaxRetries], for that one request. An endpoint function returns a [Response] with the decoded
// Data, the Body as the API sent it and the facts from the headers, such as CreditsRemaining. An error status from the
// API comes as an error that wraps an [APIError], such as a [NotFoundError], and a failed connection as a
// [TransportError]. A request is retried automatically only when it cannot have run.
//
// The README at https://github.com/Coresignal-com/coresignal-sdk-go has an example of every endpoint function.
//
// [Coresignal API]: https://docs.coresignal.com
package coresignal
