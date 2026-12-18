package coresignal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"math"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	postID     = "7535541960690840123"
	nextPostID = "7535541960690840124"
)

type postGroup[R, F any] interface {
	Collect(ctx context.Context, postID string, params *PostCollectParams, options ...RequestOption) (
		*Response[R], error)
	SearchESDSL(ctx context.Context, query map[string]any, params *SearchESDSLParams, options ...RequestOption) (
		*Response[[]string], error)
	SearchFilter(ctx context.Context, filters F, params *SearchFilterParams, options ...RequestOption) (
		*Response[[]string], error)
	IterSearchESDSL(ctx context.Context, query map[string]any, params *SearchESDSLParams,
		options ...RequestOption) iter.Seq2[string, error]
	IterSearchFilter(ctx context.Context, filters F, params *SearchFilterParams,
		options ...RequestOption) iter.Seq2[string, error]
	CollectMany(ctx context.Context, postIDs []string, params *PostCollectManyParams, options ...RequestOption) (
		*CollectManyResult[string, R], error)
	SearchAndCollect(ctx context.Context, query map[string]any, sort string, maxRecords int,
		params *PostSearchAndCollectParams, options ...RequestOption) (*PostSearchAndCollectResult[R], error)
	SearchFilterAndCollect(ctx context.Context, filters F, sort string, maxRecords int,
		params *PostSearchAndCollectParams, options ...RequestOption) (*PostSearchAndCollectResult[R], error)
}

type postSuite[R, F any] struct {
	name        string
	group       func(*Client) postGroup[R, F]
	handMade    postGroup[R, F]
	id          func(R) *int64
	filters     F
	filtersJSON string
	nullFilters F
}

func TestCompanyPost(t *testing.T) {
	testPostGroup(t, postSuite[PostCompanyResponseModel, PostCompanyFilters]{
		name: "company_post",
		group: func(client *Client) postGroup[PostCompanyResponseModel, PostCompanyFilters] {
			return client.CompanyPost
		},
		handMade: &CompanyPost{},
		id:       func(post PostCompanyResponseModel) *int64 { return post.ID },
		filters: PostCompanyFilters{
			CompanyURL:  Value("https://www.example.com/company/example-inc"),
			ArticleBody: Value("hiring"),
		},
		filtersJSON: `{"company_url": "https://www.example.com/company/example-inc", "article_body": "hiring"}`,
		nullFilters: PostCompanyFilters{ArticleBody: Value("hiring"), CommentsProfileURL: Null[string]()},
	})
}

func TestEmployeePost(t *testing.T) {
	testPostGroup(t, postSuite[PostEmployeeResponseModel, PostEmployeeFilters]{
		name: "employee_post",
		group: func(client *Client) postGroup[PostEmployeeResponseModel, PostEmployeeFilters] {
			return client.EmployeePost
		},
		handMade: &EmployeePost{},
		id:       func(post PostEmployeeResponseModel) *int64 { return post.ID },
		filters: PostEmployeeFilters{
			AuthorProfileURL: Value("https://www.example.com/in/jane-doe"),
			CommentsBody:     Value("congratulations"),
		},
		filtersJSON: `{"author_profile_url": "https://www.example.com/in/jane-doe", "comments_body": "congratulations"}`,
		nullFilters: PostEmployeeFilters{ArticleBody: Value("hiring"), CommentsProfileURL: Null[string]()},
	})
}

func postRecord(id string) string {
	return `{"id": ` + id + `, "url": "https://www.example.com/posts/` + id + `", "article_body": "Hi"}`
}

func postIDsOf(items iter.Seq2[string, error]) ([]string, error) {
	ids := []string{}
	for id, err := range items {
		if err != nil {
			return ids, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func testPostGroup[R, F any](t *testing.T, suite postSuite[R, F]) {
	ctx := context.Background()
	path := "/cdapi/v2/" + suite.name

	t.Run("Collect returns the post as the API sent it, with its whole ID", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, http.Header{"X-Credits-Remaining": {"99"}},
			postRecord(postID))

		response, err := suite.group(client).Collect(ctx, postID, nil)

		if err != nil || deref(suite.id(response.Data)) != int64(7535541960690840123) ||
			string(response.Body) != postRecord(postID) || deref(response.CreditsRemaining) != 99 {
			t.Fatalf("got %+v, %v", response, err)
		}
		want := recorded{http.MethodGet, path + "/collect/" + postID, "", []byte{}}
		if len(*requests) != 1 || !reflect.DeepEqual((*requests)[0], want) {
			t.Fatalf("sent %+v, want %+v", *requests, want)
		}
	})

	t.Run("Collect keeps a post ID above what a float64 holds exactly", func(t *testing.T) {
		client, _ := recordingClient(t, http.StatusOK, nil, `{"id":7535541960690840123}`)

		response, err := suite.group(client).Collect(ctx, postID, nil)

		if err != nil || deref(suite.id(response.Data)) != int64(7535541960690840123) {
			t.Fatalf("got the ID %v, %v, want 7535541960690840123", deref(suite.id(response.Data)), err)
		}
	})

	t.Run("Collect takes the ID with spaces around it or leading zeros", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, postRecord(postID))

		for _, id := range []string{postID, " " + postID + " ", "0" + postID, "\t00" + postID + "\n"} {
			if _, err := suite.group(client).Collect(ctx, id, nil); err != nil {
				t.Fatalf("Collect(%q) gave %v", id, err)
			}
		}

		for _, sent := range *requests {
			if sent.requestURI != path+"/collect/"+postID {
				t.Fatalf("sent %s", sent.requestURI)
			}
		}
		if len(*requests) != 4 {
			t.Fatalf("sent %d requests, want 4", len(*requests))
		}
	})

	t.Run("Collect refuses anything but the digits of a number of 1 or greater before any request", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, `{}`)

		for _, id := range []string{"", " ", "0", "000", "-5", "+5", "4.2", "1e3", "0x1F", "12 34", "a-post",
			"../search", postID + "/", "%37", "²", "٣"} {
			_, err := suite.group(client).Collect(ctx, id, nil)

			if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "post ID") {
				t.Fatalf("Collect(%q) gave %v, want an invalid argument about the post ID", id, err)
			}
		}
		if len(*requests) != 0 {
			t.Fatalf("sent %d requests", len(*requests))
		}
	})

	t.Run("Collect sends the fields as repeated parameters", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, `{"id": `+postID+`}`)

		_, err := suite.group(client).Collect(ctx, postID, &PostCollectParams{Fields: []string{"id", "article_body"}})

		if err != nil || len(*requests) != 1 ||
			(*requests)[0].requestURI != path+"/collect/"+postID+"?fields=id&fields=article_body" {
			t.Fatalf("got %v after sending %v", err, requestURIs(*requests))
		}
	})

	t.Run("Collect of a post that does not exist is a NotFoundError", func(t *testing.T) {
		client, _ := recordingClient(t, http.StatusNotFound, nil, `{"detail": "Post not found"}`)

		_, err := suite.group(client).Collect(ctx, postID, nil)

		if notFound, ok := errors.AsType[*NotFoundError](err); !ok || notFound.Message != "Post not found" {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("SearchESDSL sends the query, the sort and the paging and returns the IDs as strings", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK,
			http.Header{"X-Next-Page-After": {"cursor-2"}, "X-Total-Results": {"40"}},
			`["`+postID+`", "`+nextPostID+`"]`)
		query := map[string]any{"match": map[string]any{"article_body": "hiring"}}

		response, err := suite.group(client).SearchESDSL(ctx, query,
			&SearchESDSLParams{Sort: []string{"id"}, ItemsPerPage: new(2), After: new("cursor-1")})

		if err != nil || !slices.Equal(response.Data, []string{postID, nextPostID}) ||
			deref(response.NextPageAfter) != "cursor-2" || deref(response.TotalResults) != 40 || len(*requests) != 1 {
			t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
		}
		sent := (*requests)[0]
		if sent.method != http.MethodPost || sent.contentType != "application/json" ||
			sent.requestURI != path+"/search/es_dsl?after=cursor-1&items_per_page=2" ||
			!sameJSON(t, sent.body, `{"query": {"match": {"article_body": "hiring"}}, "sort": ["id"]}`) {
			t.Fatalf("sent %+v with the body %s", sent, sent.body)
		}
	})

	t.Run("SearchESDSL refuses a whole request body before any request", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

		_, err := suite.group(client).SearchESDSL(ctx, map[string]any{"query": matchAll()}, nil)

		if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), `top-level "query" key`) ||
			len(*requests) != 0 {
			t.Fatalf("got %v after %d requests", err, len(*requests))
		}
	})

	t.Run("SearchESDSL refuses a query over 15,000 bytes before any request", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
		long := map[string]any{"match": map[string]any{"article_body": strings.Repeat("x", 15_000)}}

		_, err := suite.group(client).SearchESDSL(ctx, long, nil)

		if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), tooLong) || len(*requests) != 0 {
			t.Fatalf("got %v after %d requests", err, len(*requests))
		}
	})

	t.Run("a long list of post IDs points to CollectMany only", func(t *testing.T) {
		client, _ := recordingClient(t, http.StatusOK, nil, `[]`)
		ids := make([]any, 1000)
		for index := range ids {
			ids[index] = postID
		}

		_, err := suite.group(client).SearchESDSL(ctx, map[string]any{"terms": map[string]any{"id": ids}}, nil)

		if err == nil || !strings.HasSuffix(err.Error(), "; to get posts by their IDs, use CollectMany") ||
			strings.Contains(err.Error(), "Bulk") {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("SearchFilter sends the filters, the sort and the paging and returns the IDs as strings", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, `["`+postID+`"]`)

		response, err := suite.group(client).SearchFilter(ctx, suite.filters,
			&SearchFilterParams{ItemsPerPage: new(5), After: new("cursor-1"), Sort: new("last_updated")})

		if err != nil || !slices.Equal(response.Data, []string{postID}) || len(*requests) != 1 {
			t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
		}
		sent := (*requests)[0]
		if sent.method != http.MethodPost || sent.contentType != "application/json" ||
			sent.requestURI != path+"/search/filter?after=cursor-1&items_per_page=5&sort=last_updated" ||
			!sameJSON(t, sent.body, suite.filtersJSON) {
			t.Fatalf("sent %+v with the body %s", sent, sent.body)
		}
	})

	t.Run("SearchFilter sends no filter left unset", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
		var none F

		_, err := suite.group(client).SearchFilter(ctx, none, nil)

		if err != nil || len(*requests) != 1 || (*requests)[0].requestURI != path+"/search/filter" ||
			string((*requests)[0].body) != `{}` {
			t.Fatalf("got %v after sending %+v", err, *requests)
		}
	})

	t.Run("SearchFilter and IterSearchFilter refuse a Null filter before any request", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, `["`+postID+`"]`)

		_, err := suite.group(client).SearchFilter(ctx, suite.nullFilters, nil)
		pages := errors.Join(errorsOf(suite.group(client).IterSearchFilter(ctx, suite.nullFilters, nil))...)

		for _, err := range []error{err, pages} {
			if !errors.Is(err, ErrInvalidArgument) ||
				!strings.Contains(err.Error(), "comments_profile_url is set with Null") {
				t.Fatalf("got %v", err)
			}
		}
		if len(*requests) != 0 {
			t.Fatalf("sent %+v", *requests)
		}
	})

	t.Run("IterSearchESDSL follows the cursor to the last page", func(t *testing.T) {
		client, requests := routedClient(t, func(request recorded) answer {
			if strings.Contains(request.requestURI, "after=cursor-1") {
				return answer{http.StatusOK, http.Header{"X-Next-Page-After": {"None"}}, `["` + nextPostID + `"]`}
			}
			return answer{http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-1"}}, `["` + postID + `"]`}
		})

		ids, err := postIDsOf(suite.group(client).IterSearchESDSL(ctx, matchAll(), nil))

		if err != nil || !slices.Equal(ids, []string{postID, nextPostID}) {
			t.Fatalf("got %v, %v", ids, err)
		}
		want := []string{path + "/search/es_dsl", path + "/search/es_dsl?after=cursor-1"}
		if uris := requestURIs(*requests); !slices.Equal(uris, want) {
			t.Fatalf("sent %v, want %v", uris, want)
		}
	})

	t.Run("IterSearchFilter keeps the filters and the sort on every page", func(t *testing.T) {
		client, requests := routedClient(t, func(request recorded) answer {
			if strings.Contains(request.requestURI, "after=cursor-1") {
				return answer{http.StatusOK, nil, `["` + nextPostID + `"]`}
			}
			return answer{http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-1"}}, `["` + postID + `"]`}
		})

		ids, err := postIDsOf(suite.group(client).IterSearchFilter(ctx, suite.filters,
			&SearchFilterParams{Sort: new("id")}))

		if err != nil || !slices.Equal(ids, []string{postID, nextPostID}) {
			t.Fatalf("got %v, %v", ids, err)
		}
		want := []string{path + "/search/filter?sort=id", path + "/search/filter?after=cursor-1&sort=id"}
		if uris := requestURIs(*requests); !slices.Equal(uris, want) {
			t.Fatalf("sent %v, want %v", uris, want)
		}
		for _, sent := range *requests {
			if !sameJSON(t, sent.body, suite.filtersJSON) {
				t.Fatalf("sent the body %s, want %s", sent.body, suite.filtersJSON)
			}
		}
	})

	t.Run("CollectMany collects each post once and goes on after a 404", func(t *testing.T) {
		client, requests := routedClient(t, func(request recorded) answer {
			if strings.Contains(request.requestURI, nextPostID) {
				return answer{http.StatusNotFound, nil, `{"detail": "Post not found"}`}
			}
			return answer{http.StatusOK, nil, postRecord(postID)}
		})

		result, err := suite.group(client).CollectMany(ctx,
			[]string{postID, " " + postID, "0" + postID, nextPostID, "a-post"},
			&PostCollectManyParams{Fields: []string{"id"}})

		if err != nil || result.StoppedBy != nil {
			t.Fatalf("got %+v, %v", result, err)
		}
		if ids := recordIDs(result.Records); !slices.Equal(ids, []string{postID}) {
			t.Fatalf("collected %v", ids)
		}
		if record := result.Records[0]; deref(suite.id(record.Data)) != int64(7535541960690840123) ||
			string(record.Body) != postRecord(postID) {
			t.Fatalf("got the record %+v", record)
		}
		if len(result.Errors) != 2 || !isAs[*NotFoundError](result.Errors[nextPostID]) ||
			!errors.Is(result.Errors["a-post"], ErrInvalidArgument) || len(result.NotCollected) != 0 {
			t.Fatalf("got the errors %v and not collected %v", result.Errors, result.NotCollected)
		}
		want := []string{path + "/collect/" + postID + "?fields=id", path + "/collect/" + nextPostID + "?fields=id"}
		if uris := requestURIs(*requests); !slices.Equal(uris, want) {
			t.Fatalf("sent %v, want %v", uris, want)
		}
	})

	unpaced := new(math.Inf(1))
	charging := func(request recorded) answer {
		switch {
		case request.method == http.MethodPost:
			return answer{http.StatusOK, nil, `["` + postID + `", "` + nextPostID + `"]`}
		case strings.Contains(request.requestURI, nextPostID):
			return answer{http.StatusOK, http.Header{"X-Credits-Charged": {"1"}}, postRecord(nextPostID)}
		default:
			return answer{http.StatusOK, http.Header{"X-Credits-Charged": {"1"}}, postRecord(postID)}
		}
	}

	t.Run("CollectMany stops before a collect that would go over MaxCredits", func(t *testing.T) {
		client, requests := routedClient(t, charging)

		result, err := suite.group(client).CollectMany(ctx, []string{postID, nextPostID},
			&PostCollectManyParams{MaxCredits: new(1)})

		if err != nil || !slices.Equal(recordIDs(result.Records), []string{postID}) ||
			!slices.Equal(result.NotCollected, []string{nextPostID}) || !errors.Is(result.StoppedBy, ErrCreditLimit) {
			t.Fatalf("got %+v, %v", result, err)
		}
		if uris := requestURIs(*requests); !slices.Equal(uris, []string{path + "/collect/" + postID}) {
			t.Fatalf("sent %v", uris)
		}
	})

	t.Run("SearchAndCollect stops before a collect that would go over MaxCredits", func(t *testing.T) {
		client, requests := routedClient(t, charging)

		result, err := suite.group(client).SearchAndCollect(ctx, matchAll(), "id", 2,
			&PostSearchAndCollectParams{RequestsPerSecond: unpaced, MaxCredits: new(1)})

		if err != nil || !slices.Equal(recordIDs(result.Records), []string{postID}) ||
			!errors.Is(result.StoppedBy, ErrCreditLimit) || result.Resume == nil ||
			!slices.Equal(result.Resume.Pending, []string{nextPostID}) {
			t.Fatalf("got %+v, %v", result, err)
		}
		want := []string{path + "/search/es_dsl?items_per_page=2", path + "/collect/" + postID}
		if uris := requestURIs(*requests); !slices.Equal(uris, want) {
			t.Fatalf("sent %v, want %v", uris, want)
		}
	})

	t.Run("SearchFilterAndCollect stops before a collect that would go over MaxCredits", func(t *testing.T) {
		client, requests := routedClient(t, charging)

		result, err := suite.group(client).SearchFilterAndCollect(ctx, suite.filters, "id", 2,
			&PostSearchAndCollectParams{RequestsPerSecond: unpaced, MaxCredits: new(1)})

		if err != nil || !slices.Equal(recordIDs(result.Records), []string{postID}) ||
			!errors.Is(result.StoppedBy, ErrCreditLimit) || result.Resume == nil ||
			!slices.Equal(result.Resume.Pending, []string{nextPostID}) {
			t.Fatalf("got %+v, %v", result, err)
		}
		want := []string{path + "/search/filter?items_per_page=2&sort=id", path + "/collect/" + postID}
		if uris := requestURIs(*requests); !slices.Equal(uris, want) {
			t.Fatalf("sent %v, want %v", uris, want)
		}
	})

	t.Run("the collect helpers refuse MaxCredits below 1 before any request", func(t *testing.T) {
		client, requests := routedClient(t, charging)
		group := suite.group(client)

		for _, below := range []int{0, -1} {
			_, many := group.CollectMany(ctx, []string{postID}, &PostCollectManyParams{MaxCredits: &below})
			_, search := group.SearchAndCollect(ctx, matchAll(), "id", 1, &PostSearchAndCollectParams{MaxCredits: &below})
			_, filter := group.SearchFilterAndCollect(ctx, suite.filters, "id", 1,
				&PostSearchAndCollectParams{MaxCredits: &below})

			for _, err := range []error{many, search, filter} {
				if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "MaxCredits") {
					t.Fatalf("MaxCredits %d gave %v", below, err)
				}
			}
		}
		if len(*requests) != 0 {
			t.Fatalf("sent %d requests", len(*requests))
		}
	})

	t.Run("SearchAndCollect keeps the post IDs as strings in the records and the resume", func(t *testing.T) {
		client, requests := routedClient(t, func(request recorded) answer {
			switch {
			case strings.Contains(request.requestURI, "/search/es_dsl"):
				return answer{http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-1"}, "X-Total-Results": {"5"}},
					`["` + postID + `", "` + nextPostID + `"]`}
			case strings.Contains(request.requestURI, nextPostID):
				return answer{http.StatusOK, nil, postRecord(nextPostID)}
			default:
				return answer{http.StatusOK, nil, postRecord(postID)}
			}
		})

		result, err := suite.group(client).SearchAndCollect(ctx, map[string]any{"match_all": map[string]any{}}, "id",
			2, nil)

		if err != nil {
			t.Fatal(err)
		}
		if ids := recordIDs(result.Records); !slices.Equal(ids, []string{postID, nextPostID}) {
			t.Fatalf("collected %v", ids)
		}
		resume := result.Resume
		if resume == nil || deref(resume.After) != "cursor-1" || !resume.MorePages || len(resume.Pending) != 0 ||
			deref(resume.TotalResults) != 5 || resume.Sort != "id" || !sameJSON(t, resume.Query, `{"match_all": {}}`) {
			t.Fatalf("got the resume %+v", resume)
		}
		want := []string{path + "/search/es_dsl?items_per_page=2", path + "/collect/" + postID,
			path + "/collect/" + nextPostID}
		if uris := requestURIs(*requests); !slices.Equal(uris, want) {
			t.Fatalf("sent %v, want %v", uris, want)
		}
	})

	t.Run("SearchFilterAndCollect sends the filters and the sort", func(t *testing.T) {
		client, requests := routedClient(t, func(request recorded) answer {
			if strings.Contains(request.requestURI, "/search/filter") {
				return answer{http.StatusOK, nil, `["` + postID + `"]`}
			}
			return answer{http.StatusOK, nil, postRecord(postID)}
		})

		result, err := suite.group(client).SearchFilterAndCollect(ctx, suite.filters, "last_updated", 1, nil)

		if err != nil || !slices.Equal(recordIDs(result.Records), []string{postID}) || result.Resume != nil {
			t.Fatalf("got %+v, %v", result, err)
		}
		want := []string{path + "/search/filter?items_per_page=1&sort=last_updated", path + "/collect/" + postID}
		if uris := requestURIs(*requests); !slices.Equal(uris, want) {
			t.Fatalf("sent %v, want %v", uris, want)
		}
		if !sameJSON(t, (*requests)[0].body, suite.filtersJSON) {
			t.Fatalf("sent the body %s, want %s", (*requests)[0].body, suite.filtersJSON)
		}
	})

	t.Run("a resume with string post IDs collects them before any search", func(t *testing.T) {
		client, requests := routedClient(t, func(recorded) answer {
			return answer{http.StatusOK, nil, postRecord(nextPostID)}
		})
		resume := &PostSearchAndCollectResume{Query: json.RawMessage(`{"match_all": {}}`), Sort: "id",
			Pending: []string{nextPostID}}

		result, err := suite.group(client).SearchAndCollect(ctx, map[string]any{"match_all": map[string]any{}}, "id",
			5, &PostSearchAndCollectParams{Resume: resume})

		if err != nil || !slices.Equal(recordIDs(result.Records), []string{nextPostID}) || result.Resume != nil {
			t.Fatalf("got %+v, %v", result, err)
		}
		if uris := requestURIs(*requests); !slices.Equal(uris, []string{path + "/collect/" + nextPostID}) {
			t.Fatalf("sent %v", uris)
		}
	})

	t.Run("SearchFilterAndCollect refuses a Null filter before any request", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, `["`+postID+`"]`)

		_, err := suite.group(client).SearchFilterAndCollect(ctx, suite.nullFilters, "id", 1, nil)

		if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "comments_profile_url is set with Null") ||
			len(*requests) != 0 {
			t.Fatalf("got %v after %d requests", err, len(*requests))
		}
	})

	t.Run("a resume whose pending holds something that is not a post ID is refused before any request",
		func(t *testing.T) {
			client, requests := recordingClient(t, http.StatusOK, nil, postRecord(postID))
			for _, pending := range []string{"", " ", postID + "x"} {
				resume := &PostSearchAndCollectResume{Query: json.RawMessage(`{"match_all": {}}`), Sort: "id",
					Pending: []string{postID, pending}}

				_, err := suite.group(client).SearchAndCollect(ctx, map[string]any{"match_all": map[string]any{}}, "id",
					5, &PostSearchAndCollectParams{Resume: resume})

				if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "not a post ID") {
					t.Fatalf("%q gave %v", pending, err)
				}
			}
			if len(*requests) != 0 {
				t.Fatalf("sent %d requests", len(*requests))
			}
		})

	t.Run("CollectMany refuses what it cannot use before any request", func(t *testing.T) {
		client, requests := recordingClient(t, http.StatusOK, nil, postRecord(postID))
		var noContext context.Context

		_, withoutContext := suite.group(client).CollectMany(noContext, []string{postID}, nil)
		_, withBadOption := suite.group(client).CollectMany(ctx, []string{postID}, nil, WithMaxRetries(-1))

		if !errors.Is(withoutContext, ErrInvalidArgument) || !errors.Is(withBadOption, ErrInvalidArgument) ||
			len(*requests) != 0 {
			t.Fatalf("got %v and %v after %d requests", withoutContext, withBadOption, len(*requests))
		}
	})

	t.Run("a group made by hand refuses every call", func(t *testing.T) {
		var none F
		_, collect := suite.handMade.Collect(ctx, postID, nil)
		_, search := suite.handMade.SearchESDSL(ctx, matchAll(), nil)
		_, filter := suite.handMade.SearchFilter(ctx, none, nil)
		_, many := suite.handMade.CollectMany(ctx, []string{postID}, nil)
		pages := errors.Join(errorsOf(suite.handMade.IterSearchFilter(ctx, none, nil))...)

		for _, err := range []error{collect, search, filter, many, pages} {
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("got %v, want an invalid argument", err)
			}
		}
	})

	t.Run("printing the group shows only its name", func(t *testing.T) {
		client, _ := recordingClient(t, http.StatusOK, nil, `{}`)

		for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
			if text := fmt.Sprintf(format, suite.group(client)); !strings.HasPrefix(text, "coresignal.") ||
				strings.Contains(text, testKey) {
				t.Fatalf("%s gives %s", format, text)
			}
		}
	})
}
