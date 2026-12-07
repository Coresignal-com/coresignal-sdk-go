package coresignal

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestAFilterIsWrittenAsTheAPITakesIt(t *testing.T) {
	cases := []struct {
		filter any
		want   string
	}{
		{Value("US"), `"US"`},
		{Values("US", "CA"), `["US","CA"]`},
		{Values[string](), `[]`},
		{Null[string](), `null`},
		{Value[int64](50), `50`},
		{Value(true), `true`},
		{Value(1.5), `1.5`},
	}
	for _, test := range cases {
		got, err := json.Marshal(test.filter)

		if err != nil || string(got) != test.want {
			t.Fatalf("json.Marshal(%#v) = %s, %v, want %s", test.filter, got, err, test.want)
		}
	}
}

func TestAnUnsetFilterIsNotSent(t *testing.T) {
	filters := MultiSourceCompanyFilters{
		HQCountryISO2:     Values("US", "CA"),
		Industry:          Null[string](),
		EmployeesCountGte: Value[int64](50),
		IsPublic:          Value(true),
	}

	got, err := json.Marshal(filters)

	want := `{"industry":null,"hq_country_iso2":["US","CA"],"employees_count_gte":50,"is_public":true}`
	if err != nil || !sameJSON(t, got, want) {
		t.Fatalf("got %s, %v, want %s", got, err, want)
	}
	if got, err := json.Marshal(MultiSourceEmployeeFilters{}); err != nil || string(got) != `{}` {
		t.Fatalf("no filters gave %s, %v", got, err)
	}
}

func sameJSON(t *testing.T, got []byte, want string) bool {
	t.Helper()
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(gotValue, wantValue)
}

func TestAnUnsetFilterIsNeverSentAsNull(t *testing.T) {
	var unset Filter[string]
	for _, value := range []any{
		unset,
		map[string]Filter[string]{"industry": unset},
		struct {
			Industry Filter[string] `json:"industry,omitempty"`
		}{},
	} {
		got, err := json.Marshal(value)

		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("json.Marshal(%#v) = %s, %v, want an invalid argument", value, got, err)
		}
	}
}

func TestAFilterIsReadBackFromJSON(t *testing.T) {
	var filters MultiSourceCompanyFilters

	err := json.Unmarshal([]byte(`{"industry": null, "hq_country_iso2": ["US", "CA"], "employees_count_gte": 50}`),
		&filters)

	if err != nil || !reflect.DeepEqual(filters.Industry, Null[string]()) ||
		!reflect.DeepEqual(filters.HQCountryISO2, Values("US", "CA")) ||
		!reflect.DeepEqual(filters.EmployeesCountGte, Value[int64](50)) || !filters.Name.IsZero() {
		t.Fatalf("got %+v, %v", filters, err)
	}
	if err := json.Unmarshal([]byte(`{"employees_count_gte": "many"}`), &filters); err == nil {
		t.Fatal("a value of another type was read")
	}
	if err := json.Unmarshal([]byte(`{"hq_country_iso2": [1]}`), &filters); err == nil {
		t.Fatal("a list of another type was read")
	}
}

func TestValuesKeepsItsOwnCopy(t *testing.T) {
	countries := []string{"US", "CA"}
	filter := Values(countries...)
	countries[0] = "LT"

	if got, err := json.Marshal(filter); err != nil || string(got) != `["US","CA"]` {
		t.Fatalf("got %s, %v", got, err)
	}
}

func TestOnlyAnUnsetFilterIsZero(t *testing.T) {
	var unset Filter[string]
	for _, filter := range []Filter[string]{Value(""), Values[string](), Null[string]()} {
		if filter.IsZero() {
			t.Fatalf("%#v is zero", filter)
		}
	}
	if !unset.IsZero() {
		t.Fatal("an unset filter is not zero")
	}
}

func TestAGeneratedRecordDecodesAndLeavesOutAValueOfAnotherType(t *testing.T) {
	body := []byte(`{"id": 7, "company_name": "Example Inc", "employees_count": "many", "founded_year": 1999,
		"new_field": {"a": 1}}`)

	record, err := decode[MultiSourceCompanyResponseModel](body)

	if err != nil || record.ID == nil || *record.ID != 7 || record.CompanyName == nil ||
		*record.CompanyName != "Example Inc" || record.EmployeesCount != nil {
		t.Fatalf("got %+v, %v", record, err)
	}
}

func TestABundleHasItsValuesAsConstants(t *testing.T) {
	bundles := []MultiSourceCompanyBundle{
		MultiSourceCompanyBundleCompanyIntelligence, MultiSourceCompanyBundleCoreCompanyData,
	}

	if got, err := json.Marshal(bundles); err != nil || string(got) != `["company_intelligence","core_company_data"]` {
		t.Fatalf("got %s, %v", got, err)
	}
}
