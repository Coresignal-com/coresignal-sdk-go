package coresignal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultBaseURL      = "https://api.coresignal.com"
	defaultTimeout      = 60 * time.Second
	connectTimeout      = 10 * time.Second
	defaultMaxRetries   = 2
	apiKeyEnvVar        = "CORESIGNAL_API_KEY"
	requestSource       = "sdk_go"
	firstRetryDelay     = 500 * time.Millisecond
	maxRetryDelay       = 60 * time.Second
	maxBackoffDoublings = 10
	maxIdleConnections  = 100
	hiddenAPIKey        = "[API key]"
	bulkCollectPath     = "/v2/data_requests/"
	rateLimitHint       = "The API limits requests per second per API key."
	bulkCollectHint     = "Collect fewer records, with Limit or fewer IDs, or discuss your credit needs with your " +
		"account manager or explore available plans in the self-service platform."
	agenticSearchHint = "Add more credits to continue."
	creditsHint       = "Discuss your credit needs with your account manager or explore available plans in the " +
		"self-service platform."
)

var hintsByStatus = map[int]string{
	http.StatusUnauthorized:    "Check that the API key passed to the client, or in " + apiKeyEnvVar + ", is valid.",
	http.StatusPaymentRequired: creditsHint,
	http.StatusForbidden:       "This API key cannot use this service. Check that you use the right team's API key.",
}

func errorHint(statusCode int, wait *time.Duration, path string) string {
	switch {
	case statusCode == http.StatusTooManyRequests:
		return rateLimitHint + " " + waitAdvice(wait)
	case statusCode == http.StatusPaymentRequired && strings.Contains(path, bulkCollectPath):
		return bulkCollectHint
	case statusCode == http.StatusPaymentRequired && strings.Contains(path, agenticSearchPath+"/"):
		return agenticSearchHint
	}
	return hintsByStatus[statusCode]
}

func waitAdvice(wait *time.Duration) string {
	if wait == nil || *wait <= 0 {
		return "Wait and retry later."
	}
	seconds := int64(math.Ceil(wait.Seconds()))
	if seconds == 1 {
		return "Wait 1 second and retry."
	}
	return fmt.Sprintf("Wait %d seconds and retry.", seconds)
}

var (
	messageKeys   = []string{"detail", "message", "Error", "error"}
	apiKeyPattern = regexp.MustCompile(`^[\x21-\x7e]+$`)
	decimalNumber = regexp.MustCompile(`^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$`)
	goRelease     = regexp.MustCompile(`go(\d+)\.(\d+)`)
)

func checkedAPIKey(apiKey string) (string, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return "", invalidArgument("no API key: pass WithAPIKey or set the " + apiKeyEnvVar + " environment variable")
	}
	if !apiKeyPattern.MatchString(key) {
		return "", invalidArgument("the API key contains characters an HTTP header cannot carry, such as a space " +
			"or a line break; check where the key was read from")
	}
	return key, nil
}

func checkedTimeout(timeout time.Duration) error {
	if timeout <= 0 {
		return invalidArgument("the timeout must be greater than 0")
	}
	return nil
}

func checkedMaxRetries(maxRetries int) error {
	if maxRetries < 0 {
		return invalidArgument("max retries must be 0 or greater")
	}
	return nil
}

func checkedBaseURL(baseURL string) (string, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
		parsed.User != nil || strings.ContainsAny(baseURL, "?#") {
		return "", invalidArgument("the base URL must be an http or https URL without credentials, a query or a " +
			"fragment, such as " + defaultBaseURL)
	}
	return strings.TrimRight(baseURL, "/"), nil
}

func goVersion(version string) string {
	match := goRelease.FindStringSubmatch(version)
	if match == nil {
		return "unknown"
	}
	return match[1] + "." + match[2]
}

func userAgent() string {
	return "coresignal-sdk-go/" + Version + " go/" + goVersion(runtime.Version())
}

func requestHeader(apiKey string) http.Header {
	header := http.Header{}
	header.Set("apikey", apiKey)
	header.Set("x-request-source", requestSource)
	header.Set("User-Agent", userAgent())
	header.Set("Accept", "application/json")
	return header
}

func hideAPIKey(text, apiKey string) string {
	if apiKey == "" {
		return text
	}
	return strings.ReplaceAll(text, apiKey, hiddenAPIKey)
}

func isUnreserved(character byte) bool {
	return 'A' <= character && character <= 'Z' || 'a' <= character && character <= 'z' ||
		'0' <= character && character <= '9' || strings.IndexByte("-._~", character) >= 0
}

func escapePathPart(part string) string {
	var escaped strings.Builder
	for index := range len(part) {
		character := part[index]
		if isUnreserved(character) {
			escaped.WriteByte(character)
		} else {
			fmt.Fprintf(&escaped, "%%%02X", character)
		}
	}
	return escaped.String()
}

func pathSegment(value string) (string, error) {
	text, _, _ := strings.Cut(value, "#")
	text = strings.TrimSpace(text)
	if text == "" {
		return "", invalidArgument("a profile URL or shorthand name must not be empty once its # fragment is removed")
	}
	parts := strings.Split(text, "/")
	for index, part := range parts {
		if part == "." || part == ".." {
			return "", invalidArgument("a profile URL or shorthand name must not have a . or .. path segment")
		}
		parts[index] = escapePathPart(part)
	}
	return strings.Join(parts, "/"), nil
}

func idSegment(id int64) (string, error) {
	if id < 0 {
		return "", invalidArgument("an ID must be 0 or greater")
	}
	return strconv.FormatInt(id, 10), nil
}

func queryValues(params any) (url.Values, error) {
	values := url.Values{}
	value := reflect.ValueOf(params)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return values, nil
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return values, nil
	}
	for index := range value.NumField() {
		name := value.Type().Field(index).Tag.Get("url")
		if name != "" && name != "-" {
			if err := addQueryValue(values, name, value.Field(index)); err != nil {
				return nil, err
			}
		}
	}
	return values, nil
}

func addQueryValue(values url.Values, name string, value reflect.Value) error {
	switch value.Kind() {
	case reflect.Pointer:
		if !value.IsNil() {
			return addQueryValue(values, name, value.Elem())
		}
	case reflect.Slice, reflect.Array:
		for index := range value.Len() {
			if err := addQueryValue(values, name, value.Index(index)); err != nil {
				return err
			}
		}
	case reflect.String:
		values.Add(name, value.String())
	case reflect.Bool:
		values.Add(name, strconv.FormatBool(value.Bool()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		values.Add(name, strconv.FormatInt(value.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		values.Add(name, strconv.FormatUint(value.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		if math.IsNaN(value.Float()) || math.IsInf(value.Float(), 0) {
			return invalidArgument("the query parameter " + name + " must be a finite number")
		}
		values.Add(name, strconv.FormatFloat(value.Float(), 'f', -1, value.Type().Bits()))
	}
	return nil
}

func jsonBody(value any) ([]byte, error) {
	var body bytes.Buffer
	encoder := json.NewEncoder(&body)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("%w: the request body cannot be written as JSON: %w", ErrInvalidArgument, err)
	}
	return bytes.TrimSuffix(body.Bytes(), []byte("\n")), nil
}

func decode[T any](body []byte) (T, error) {
	var data T
	if len(bytes.TrimSpace(body)) == 0 {
		return data, nil
	}
	err := json.Unmarshal(body, &data)
	if _, typeChanged := errors.AsType[*json.UnmarshalTypeError](err); !typeChanged {
		return data, err
	}
	var tolerant T
	decodeTolerantly(body, reflect.ValueOf(&tolerant).Elem())
	return tolerant, nil
}

func decodeTolerantly(raw []byte, target reflect.Value) bool {
	err := json.Unmarshal(raw, target.Addr().Interface())
	if err == nil {
		return true
	}
	target.SetZero()
	if _, typeChanged := errors.AsType[*json.UnmarshalTypeError](err); !typeChanged {
		return false
	}
	switch target.Kind() {
	case reflect.Pointer:
		element := reflect.New(target.Type().Elem())
		if !decodeTolerantly(raw, element.Elem()) {
			return false
		}
		target.Set(element)
		return true
	case reflect.Struct:
		var object map[string]json.RawMessage
		if json.Unmarshal(raw, &object) != nil {
			return false
		}
		for key, value := range object {
			if field, found := jsonField(target, key); found {
				decodeTolerantly(value, field)
			}
		}
		return true
	case reflect.Slice:
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return false
		}
		slice := reflect.MakeSlice(target.Type(), 0, len(items))
		for _, item := range items {
			element := reflect.New(target.Type().Elem()).Elem()
			if decodeTolerantly(item, element) {
				slice = reflect.Append(slice, element)
			}
		}
		target.Set(slice)
		return true
	case reflect.Map:
		var object map[string]json.RawMessage
		if target.Type().Key().Kind() != reflect.String || json.Unmarshal(raw, &object) != nil {
			return false
		}
		values := reflect.MakeMapWithSize(target.Type(), len(object))
		for key, item := range object {
			element := reflect.New(target.Type().Elem()).Elem()
			if decodeTolerantly(item, element) {
				values.SetMapIndex(reflect.ValueOf(key).Convert(target.Type().Key()), element)
			}
		}
		target.Set(values)
		return true
	default:
		return false
	}
}

func jsonField(object reflect.Value, key string) (reflect.Value, bool) {
	var folded reflect.Value
	for index := range object.NumField() {
		field := object.Type().Field(index)
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if !field.IsExported() || name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		if name == key {
			return object.Field(index), true
		}
		if !folded.IsValid() && strings.EqualFold(name, key) {
			folded = object.Field(index)
		}
	}
	return folded, folded.IsValid()
}

func intHeader(header http.Header, name string) *int {
	number, err := strconv.Atoi(strings.TrimSpace(header.Get(name)))
	if err != nil {
		return nil
	}
	return &number
}

func cursorHeader(header http.Header, name string) *string {
	values := header.Values(name)
	if len(values) == 0 {
		return nil
	}
	cursor := strings.TrimSpace(values[0])
	if cursor == "" || cursor == "None" {
		return nil
	}
	return &cursor
}

func textHeader(header http.Header, name string) *string {
	values := header.Values(name)
	if len(values) == 0 {
		return nil
	}
	return &values[0]
}

func hasContent(raw json.RawMessage) bool {
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return false
	}
	switch value := value.(type) {
	case bool:
		return value
	case float64:
		return value != 0
	case string:
		return value != ""
	case []any:
		return len(value) > 0
	case map[string]any:
		return len(value) > 0
	default:
		return false
	}
}

func compactJSON(raw json.RawMessage) string {
	var compact bytes.Buffer
	if json.Compact(&compact, raw) != nil {
		return string(raw)
	}
	return compact.String()
}

func serverMessage(body []byte, reason string, statusCode int) string {
	var object map[string]json.RawMessage
	if json.Unmarshal(body, &object) == nil {
		for _, key := range messageKeys {
			raw, found := object[key]
			if !found {
				continue
			}
			var text string
			if json.Unmarshal(raw, &text) == nil {
				if text != "" {
					return text
				}
				continue
			}
			if hasContent(raw) {
				return compactJSON(raw)
			}
		}
	}
	var text string
	if json.Unmarshal(body, &text) != nil {
		var value any
		if json.Unmarshal(body, &value) == nil {
			text = ""
		} else {
			text = strings.ToValidUTF8(string(body), string(utf8.RuneError))
		}
	}
	if text = strings.TrimSpace(text); text != "" {
		return text
	}
	if reason != "" {
		return reason
	}
	return "HTTP " + strconv.Itoa(statusCode)
}

func reasonPhrase(status string, statusCode int) string {
	if reason, found := strings.CutPrefix(status, strconv.Itoa(statusCode)+" "); found && reason != "" {
		return reason
	}
	return http.StatusText(statusCode)
}

func seconds(value float64) time.Duration {
	if value >= float64(math.MaxInt64)/float64(time.Second) {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(value * float64(time.Second))
}

func retryAfter(header http.Header, now time.Time) *time.Duration {
	values := header.Values("Retry-After")
	if len(values) == 0 {
		return nil
	}
	text := strings.TrimSpace(values[0])
	var delay time.Duration
	if decimalNumber.MatchString(text) {
		number, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsInf(number, 0) {
			return nil
		}
		delay = seconds(number)
	} else {
		moment, err := http.ParseTime(text)
		if err != nil {
			return nil
		}
		delay = moment.Sub(now)
	}
	delay = max(delay, 0)
	return &delay
}

var jitter = rand.Float64

func backoffDelay(attempts int) time.Duration {
	doublings := min(attempts-1, maxBackoffDoublings)
	delay := min(firstRetryDelay<<doublings, maxRetryDelay)
	return time.Duration(float64(delay) * (0.5 + jitter()/2))
}

func retryDelay(statusCode int, header http.Header, attempts int, now time.Time) (time.Duration, bool) {
	if statusCode != http.StatusTooManyRequests && statusCode != http.StatusServiceUnavailable {
		return 0, false
	}
	wait := retryAfter(header, now)
	if wait == nil {
		return backoffDelay(attempts), true
	}
	return *wait, *wait <= maxRetryDelay
}

func isConnectFailure(err error) bool {
	failure, found := errors.AsType[*net.OpError](err)
	return found && (failure.Op == "dial" || failure.Op == "proxyconnect")
}
