// Code generated from the public Coresignal API specification. DO NOT EDIT.

package coresignal

// CompanyIDsItem is the CompanyIdsItem schema of the Coresignal API.
type CompanyIDsItem struct {
	// It holds text (string) or a number (float64), as the API sends it.
	LiCompanyID any `json:"li_company_id,omitempty"`
	// It holds text (string) or a number (float64), as the API sends it.
	GdCompanyID any `json:"gd_company_id,omitempty"`
	// It holds text (string) or a number (float64), as the API sends it.
	IndCompanyID any `json:"ind_company_id,omitempty"`
}

// CompanyLocationItem is the CompanyLocationItem schema of the Coresignal API.
type CompanyLocationItem struct {
	LocationAddress *string `json:"location_address,omitempty"`
	IsPrimary       *int64  `json:"is_primary,omitempty"`
}

// CompanyTechnologyItem is the CompanyTechnologyItem schema of the Coresignal API.
type CompanyTechnologyItem struct {
	Technology      *string `json:"technology,omitempty"`
	FirstVerifiedAt *string `json:"first_verified_at,omitempty"`
	LastVerifiedAt  *string `json:"last_verified_at,omitempty"`
}

// JobSourceItem is the JobSourceItem schema of the Coresignal API.
type JobSourceItem struct {
	// It holds text (string) or a number (float64), as the API sends it.
	SourceID  any     `json:"source_id,omitempty"`
	Source    *string `json:"source,omitempty"`
	UpdatedAt *string `json:"updated_at,omitempty"`
	URL       *string `json:"url,omitempty"`
	Status    *string `json:"status,omitempty"`
}

// MultiSourceJobPreview is the MultiSourceJobPreview schema of the Coresignal API.
type MultiSourceJobPreview struct {
	ID          *int64   `json:"id,omitempty"`
	CreatedAt   *string  `json:"created_at,omitempty"`
	Title       *string  `json:"title,omitempty"`
	Location    *string  `json:"location,omitempty"`
	CompanyName *string  `json:"company_name,omitempty"`
	Score       *float64 `json:"_score,omitempty"`
}

// MultiSourceJobResponseModel is the MultiSourceJobResponseModel schema of the Coresignal API.
type MultiSourceJobResponseModel struct {
	ID                                          *int64                  `json:"id,omitempty"`
	JobIDExpired                                *int64                  `json:"job_id_expired,omitempty"`
	CreatedAt                                   *string                 `json:"created_at,omitempty"`
	UpdatedAt                                   *string                 `json:"updated_at,omitempty"`
	DatePosted                                  *string                 `json:"date_posted,omitempty"`
	ValidThrough                                *string                 `json:"valid_through,omitempty"`
	Status                                      *int64                  `json:"status,omitempty"`
	Location                                    *string                 `json:"location,omitempty"`
	Country                                     *string                 `json:"country,omitempty"`
	City                                        *string                 `json:"city,omitempty"`
	State                                       *string                 `json:"state,omitempty"`
	Latitude                                    *float64                `json:"latitude,omitempty"`
	Longitude                                   *float64                `json:"longitude,omitempty"`
	Title                                       *string                 `json:"title,omitempty"`
	Description                                 *string                 `json:"description,omitempty"`
	Department                                  *string                 `json:"department,omitempty"`
	ManagementLevel                             *string                 `json:"management_level,omitempty"`
	IsDecisionMaker                             *bool                   `json:"is_decision_maker,omitempty"`
	Seniority                                   *string                 `json:"seniority,omitempty"`
	Functions                                   []string                `json:"functions,omitempty"`
	ExternalURL                                 *string                 `json:"external_url,omitempty"`
	Recruiter                                   *RecruiterItem          `json:"recruiter,omitempty"`
	ApplicantsCount                             *string                 `json:"applicants_count,omitempty"`
	EmploymentType                              []string                `json:"employment_type,omitempty"`
	JobSources                                  []JobSourceItem         `json:"job_sources,omitempty"`
	CompanyIDs                                  *CompanyIDsItem         `json:"company_ids,omitempty"`
	CompanyName                                 *string                 `json:"company_name,omitempty"`
	CompanyURL                                  *string                 `json:"company_url,omitempty"`
	CompanyDomain                               *string                 `json:"company_domain,omitempty"`
	CompanyLogoURL                              *string                 `json:"company_logo_url,omitempty"`
	CompanyDescription                          *string                 `json:"company_description,omitempty"`
	CompanySizeRange                            *string                 `json:"company_size_range,omitempty"`
	CompanyEmployeesCount                       *int64                  `json:"company_employees_count,omitempty"`
	CompanyFollowers                            *int64                  `json:"company_followers,omitempty"`
	CompanyIndustry                             *string                 `json:"company_industry,omitempty"`
	CompanyEnrichedKeywords                     []string                `json:"company_enriched_keywords,omitempty"`
	CompanyHQRegion                             []string                `json:"company_hq_region,omitempty"`
	CompanyHQCountry                            *string                 `json:"company_hq_country,omitempty"`
	CompanyHQCountryISO2                        *string                 `json:"company_hq_country_iso2,omitempty"`
	CompanyHQCountryISO3                        *string                 `json:"company_hq_country_iso3,omitempty"`
	CompanyHQLocation                           *string                 `json:"company_hq_location,omitempty"`
	CompanyHQFullAddress                        *string                 `json:"company_hq_full_address,omitempty"`
	CompanyHQCity                               *string                 `json:"company_hq_city,omitempty"`
	CompanyHQState                              *string                 `json:"company_hq_state,omitempty"`
	CompanyHQStreet                             *string                 `json:"company_hq_street,omitempty"`
	CompanyHQZipcode                            *string                 `json:"company_hq_zipcode,omitempty"`
	CompanyLocationsFull                        []CompanyLocationItem   `json:"company_locations_full,omitempty"`
	CompanyLastFundingRoundType                 *string                 `json:"company_last_funding_round_type,omitempty"`
	CompanyLastFundingRoundAnnouncedDate        *string                 `json:"company_last_funding_round_announced_date,omitempty"`
	CompanyLastFundingRoundLeadInvestors        []string                `json:"company_last_funding_round_lead_investors,omitempty"`
	CompanyLastFundingRoundAmountRaised         *int64                  `json:"company_last_funding_round_amount_raised,omitempty"`
	CompanyLastFundingRoundAmountRaisedCurrency *string                 `json:"company_last_funding_round_amount_raised_currency,omitempty"`
	CompanyLastFundingRoundNumInvestors         *int64                  `json:"company_last_funding_round_num_investors,omitempty"`
	CompanyTechnologies                         []CompanyTechnologyItem `json:"company_technologies,omitempty"`
	CompanyType                                 *string                 `json:"company_type,omitempty"`
	Salary                                      []SalaryItem            `json:"salary,omitempty"`
	Benefits                                    []string                `json:"benefits,omitempty"`
	IsUrgentlyHiring                            *bool                   `json:"is_urgently_hiring,omitempty"`
	IsEasyApply                                 *bool                   `json:"is_easy_apply,omitempty"`
	IsResponsiveEmployer                        *bool                   `json:"is_responsive_employer,omitempty"`
	ShiftSchedule                               []string                `json:"shift_schedule,omitempty"`
	AcceptsRemote                               *bool                   `json:"accepts_remote,omitempty"`
}

// RecruiterItem is the RecruiterItem schema of the Coresignal API.
type RecruiterItem struct {
	ProfileURL *string `json:"profile_url,omitempty"`
	FullName   *string `json:"full_name,omitempty"`
	FirstName  *string `json:"first_name,omitempty"`
	MiddleName *string `json:"middle_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
}

// SalaryItem is the SalaryItem schema of the Coresignal API.
type SalaryItem struct {
	MinValue *float64 `json:"min_value,omitempty"`
	MaxValue *float64 `json:"max_value,omitempty"`
	Currency *string  `json:"currency,omitempty"`
	Type     *string  `json:"type,omitempty"`
	Text     *string  `json:"text,omitempty"`
	Source   *string  `json:"source,omitempty"`
}
