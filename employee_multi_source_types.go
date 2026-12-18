// Code generated from the public Coresignal API specification. DO NOT EDIT.

package coresignal

// AwardsItem is the AwardsItem schema of the Coresignal API.
type AwardsItem struct {
	Title          *string `json:"title,omitempty"`
	Issuer         *string `json:"issuer,omitempty"`
	Description    *string `json:"description,omitempty"`
	Date           *string `json:"date,omitempty"`
	DateYear       *int64  `json:"date_year,omitempty"`
	DateMonth      *int64  `json:"date_month,omitempty"`
	OrderInProfile *int64  `json:"order_in_profile,omitempty"`
}

// CertificationsItem is the CertificationsItem schema of the Coresignal API.
type CertificationsItem struct {
	Title              *string `json:"title,omitempty"`
	Issuer             *string `json:"issuer,omitempty"`
	IssuerURL          *string `json:"issuer_url,omitempty"`
	CredentialID       *string `json:"credential_id,omitempty"`
	CertificateURL     *string `json:"certificate_url,omitempty"`
	CertificateLogoURL *string `json:"certificate_logo_url,omitempty"`
	DateFrom           *string `json:"date_from,omitempty"`
	DateFromYear       *int64  `json:"date_from_year,omitempty"`
	DateFromMonth      *int64  `json:"date_from_month,omitempty"`
	DateTo             *string `json:"date_to,omitempty"`
	DateToYear         *int64  `json:"date_to_year,omitempty"`
	DateToMonth        *int64  `json:"date_to_month,omitempty"`
	OrderInProfile     *int64  `json:"order_in_profile,omitempty"`
}

// CompaniesEngagedWithItem is the CompaniesEngagedWithItem schema of the Coresignal API.
type CompaniesEngagedWithItem struct {
	ID                  *int64  `json:"id,omitempty"`
	Name                *string `json:"name,omitempty"`
	ShorthandName       *string `json:"shorthand_name,omitempty"`
	CompanyURL          *string `json:"company_url,omitempty"`
	PostsReactedCount   *int64  `json:"posts_reacted_count,omitempty"`
	PostsCommentedCount *int64  `json:"posts_commented_count,omitempty"`
	PostsRepostedCount  *int64  `json:"posts_reposted_count,omitempty"`
	LastSignalDate      *string `json:"last_signal_date,omitempty"`
	LastEngagedPostURL  *string `json:"last_engaged_post_url,omitempty"`
}

// CompaniesMentionedItem is the CompaniesMentionedItem schema of the Coresignal API.
type CompaniesMentionedItem struct {
	ID            *int64  `json:"id,omitempty"`
	Name          *string `json:"name,omitempty"`
	ShorthandName *string `json:"shorthand_name,omitempty"`
	CompanyURL    *string `json:"company_url,omitempty"`
	MentionsCount *int64  `json:"mentions_count,omitempty"`
}

// CompanyStockTickerItem is the CompanyStockTickerItem schema of the Coresignal API.
type CompanyStockTickerItem struct {
	Exchange *string `json:"exchange,omitempty"`
	Ticker   *string `json:"ticker,omitempty"`
}

// CoursesItem is the CoursesItem schema of the Coresignal API.
type CoursesItem struct {
	Organizer      *string `json:"organizer,omitempty"`
	Title          *string `json:"title,omitempty"`
	OrderInProfile *int64  `json:"order_in_profile,omitempty"`
}

// EventsItem is the EventsItem schema of the Coresignal API.
type EventsItem struct {
	Name     *string `json:"name,omitempty"`
	Role     *string `json:"role,omitempty"`
	Date     *string `json:"date,omitempty"`
	Location *string `json:"location,omitempty"`
}

// ExitsItem is the ExitsItem schema of the Coresignal API.
type ExitsItem struct {
	CompanyName        *string `json:"company_name,omitempty"`
	CompanyDescription *string `json:"company_description,omitempty"`
}

// ExperienceRecentlyStartedItem is the ExperienceRecentlyStartedItem schema of the Coresignal API.
type ExperienceRecentlyStartedItem struct {
	CompanyID            *int64  `json:"company_id,omitempty"`
	CompanyName          *string `json:"company_name,omitempty"`
	CompanyURL           *string `json:"company_url,omitempty"`
	CompanyShorthandName *string `json:"company_shorthand_name,omitempty"`
	DateFrom             *string `json:"date_from,omitempty"`
	DateTo               *string `json:"date_to,omitempty"`
	Title                *string `json:"title,omitempty"`
	IdentificationDate   *string `json:"identification_date,omitempty"`
}

// GitHubReposSummaryItem is the GitHubReposSummaryItem schema of the Coresignal API.
type GitHubReposSummaryItem struct {
	Name               *string `json:"name,omitempty"`
	Summary            *string `json:"summary,omitempty"`
	Stars              *int64  `json:"stars,omitempty"`
	ContributionsCount *int64  `json:"contributions_count,omitempty"`
}

// InternalPromotionRate is the InternalPromotionRate schema of the Coresignal API.
type InternalPromotionRate struct {
	PromotionCount        *int64   `json:"promotion_count,omitempty"`
	AvgMonthsPerPromotion *float64 `json:"avg_months_per_promotion,omitempty"`
	RecentlyPromoted      *bool    `json:"recently_promoted,omitempty"`
}

// LanguageSItem is the LanguageSItem schema of the Coresignal API.
type LanguageSItem struct {
	Language       *string `json:"language,omitempty"`
	Proficiency    *string `json:"proficiency,omitempty"`
	OrderInProfile *int64  `json:"order_in_profile,omitempty"`
}

// MultiSourceEmployeeFilters is the MultiSourceEmployeeFilters schema of the Coresignal API. Set the fields to send; a field left unset is not sent.
type MultiSourceEmployeeFilters struct {
	// Full name.
	//
	// Set it with Value, Values or Null.
	FullName Filter[string] `json:"full_name,omitzero"`
	// Profile headline.
	//
	// Set it with Value, Values or Null.
	Headline Filter[string] `json:"headline,omitzero"`
	// Profile summary.
	//
	// Set it with Value, Values or Null.
	Summary Filter[string] `json:"summary,omitzero"`
	// Searches the summary and the description and position title of every experience; a match in any of them counts.
	//
	// Set it with Value, Values or Null.
	Keyword Filter[string] `json:"keyword,omitzero"`
	// Skills inferred from the profile. E.g.: 'Python'.
	//
	// Set it with Value, Values or Null.
	InferredSkills Filter[string] `json:"inferred_skills,omitzero"`
	// Professional network profile URL or shorthand name.
	//
	// Set it with Value, Values or Null.
	ProfessionalNetworkURL Filter[string] `json:"professional_network_url,omitzero"`
	// Whether the employee has a current experience.
	//
	// Set it with Value or Null.
	IsWorking Filter[bool] `json:"is_working,omitzero"`
	// Whether the employee holds a decision-making position.
	//
	// Set it with Value or Null.
	IsDecisionMaker Filter[bool] `json:"is_decision_maker,omitzero"`
	// Minimum total work experience in months.
	//
	// Set it with Value[int64] or Null.
	TotalExperienceDurationMonthsGte Filter[int64] `json:"total_experience_duration_months_gte,omitzero"`
	// Maximum total work experience in months.
	//
	// Set it with Value[int64] or Null.
	TotalExperienceDurationMonthsLte Filter[int64] `json:"total_experience_duration_months_lte,omitzero"`
	// Minimum median of the projected total salary, compared in the currency and period stored on the record.
	//
	// Set it with Value[float64] or Null.
	ProjectedTotalSalaryMedianGte Filter[float64] `json:"projected_total_salary_median_gte,omitzero"`
	// Maximum median of the projected total salary, compared in the currency and period stored on the record.
	//
	// Set it with Value[float64] or Null.
	ProjectedTotalSalaryMedianLte Filter[float64] `json:"projected_total_salary_median_lte,omitzero"`
	// Location as a single string. E.g.: 'Berlin, Germany'.
	//
	// Set it with Value, Values or Null.
	LocationFull Filter[string] `json:"location_full,omitzero"`
	// Country name, matched whole and case insensitive. E.g.: 'United States'. A code such as 'US' does not match it; use `location_country_iso2` for codes.
	//
	// Set it with Value, Values or Null.
	LocationCountry Filter[string] `json:"location_country,omitzero"`
	// Two-letter ISO 3166-1 alpha-2 country code. E.g.: 'US', ['US', 'GB'].
	//
	// Set it with Value, Values or Null.
	LocationCountryISO2 Filter[string] `json:"location_country_iso2,omitzero"`
	// City.
	//
	// Set it with Value, Values or Null.
	LocationCity Filter[string] `json:"location_city,omitzero"`
	// Position title of a current experience.
	//
	// Set it with Value, Values or Null.
	ActiveExperienceTitle Filter[string] `json:"active_experience_title,omitzero"`
	// Management level of the current position. E.g.: 'Senior', 'Director'.
	//
	// Set it with Value, Values or Null.
	ActiveExperienceManagementLevel Filter[string] `json:"active_experience_management_level,omitzero"`
	// Department of the current position. E.g.: 'Engineering and Technical'.
	//
	// Set it with Value, Values or Null.
	ActiveExperienceDepartment Filter[string] `json:"active_experience_department,omitzero"`
	// Company ID of the current employer.
	//
	// Set it with Value[int64], Values[int64] or Null.
	ActiveExperienceCompanyID Filter[int64] `json:"active_experience_company_id,omitzero"`
	// Name of a current employer.
	//
	// Set it with Value, Values or Null.
	ActiveExperienceCompanyName Filter[string] `json:"active_experience_company_name,omitzero"`
	// Industry of a current employer.
	//
	// Set it with Value, Values or Null.
	ActiveExperienceCompanyIndustry Filter[string] `json:"active_experience_company_industry,omitzero"`
	// Whether a current employer sells software as a service.
	//
	// Set it with Value or Null.
	ActiveExperienceCompanyIsSaas Filter[bool] `json:"active_experience_company_is_saas,omitzero"`
	// Business model of a current employer.
	//
	// Set it with Value, Values or Null.
	ActiveExperienceCompanyBusinessModel Filter[string] `json:"active_experience_company_business_model,omitzero"`
	// Business areas of a current employer.
	//
	// Set it with Value, Values or Null.
	ActiveExperienceCompanyBusinessAreas Filter[string] `json:"active_experience_company_business_areas,omitzero"`
	// true narrows the `experience_` parameters, the null ones included, to a current experience, false to a past one.
	//
	// Set it with Value or Null.
	ActiveExperience Filter[bool] `json:"active_experience,omitzero"`
	// Position title of an experience.
	//
	// Set it with Value, Values or Null.
	ExperiencePositionTitle Filter[string] `json:"experience_position_title,omitzero"`
	// Company name of an experience.
	//
	// Set it with Value, Values or Null.
	ExperienceCompanyName Filter[string] `json:"experience_company_name,omitzero"`
	// Company name of an experience, matched whole and case sensitive.
	//
	// Set it with Value, Values or Null.
	ExactExperienceCompanyName Filter[string] `json:"exact_experience_company_name,omitzero"`
	// Company website of an experience, matched on its domain. E.g.: 'coresignal.com'.
	//
	// Set it with Value, Values or Null.
	ExperienceCompanyWebsite Filter[string] `json:"experience_company_website,omitzero"`
	// Company website of an experience, matched whole.
	//
	// Set it with Value, Values or Null.
	ExactExperienceCompanyWebsite Filter[string] `json:"exact_experience_company_website,omitzero"`
	// Company professional network URL of an experience. Takes the full URL; a shorthand name does not match.
	//
	// Set it with Value, Values or Null.
	ExperienceCompanyProfessionalNetworkURL Filter[string] `json:"experience_company_professional_network_url,omitzero"`
	// Company industry of an experience.
	//
	// Set it with Value, Values or Null.
	ExperienceCompanyIndustry Filter[string] `json:"experience_company_industry,omitzero"`
	// Company size range of an experience as stored on the record. E.g.: '1000-5000'.
	//
	// Set it with Value, Values or Null.
	ExperienceCompanySizeRange Filter[string] `json:"experience_company_size_range,omitzero"`
	// Company ID of an experience.
	//
	// Set it with Value[int64], Values[int64] or Null.
	ExperienceCompanyID Filter[int64] `json:"experience_company_id,omitzero"`
	// Minimum employee count of the company of an experience.
	//
	// Set it with Value[int64] or Null.
	ExperienceCompanyEmployeesCountGte Filter[int64] `json:"experience_company_employees_count_gte,omitzero"`
	// Maximum employee count of the company of an experience.
	//
	// Set it with Value[int64] or Null.
	ExperienceCompanyEmployeesCountLte Filter[int64] `json:"experience_company_employees_count_lte,omitzero"`
	// Earliest start of an experience, as 'YYYY' or 'Month YYYY'. E.g.: '2020', 'January 2020'.
	//
	// Set it with Value or Null.
	ExperienceDateFromGte Filter[string] `json:"experience_date_from_gte,omitzero"`
	// Latest end of an experience, as 'YYYY' or 'Month YYYY'. A current experience has no end, so it does not match.
	//
	// Set it with Value or Null.
	ExperienceDateToLte Filter[string] `json:"experience_date_to_lte,omitzero"`
	// Description of an experience.
	//
	// Set it with Value, Values or Null.
	ExperienceDescription Filter[string] `json:"experience_description,omitzero"`
	// Institution name of an education.
	//
	// Set it with Value, Values or Null.
	EducationInstitutionName Filter[string] `json:"education_institution_name,omitzero"`
	// Institution name of an education, matched whole and case sensitive.
	//
	// Set it with Value, Values or Null.
	ExactEducationInstitutionName Filter[string] `json:"exact_education_institution_name,omitzero"`
	// Institution profile URL of an education.
	//
	// Set it with Value, Values or Null.
	EducationInstitutionURL Filter[string] `json:"education_institution_url,omitzero"`
	// Degree of an education. E.g.: 'Bachelor of Science'.
	//
	// Set it with Value, Values or Null.
	EducationDegree Filter[string] `json:"education_degree,omitzero"`
	// Description of an education.
	//
	// Set it with Value, Values or Null.
	EducationDescription Filter[string] `json:"education_description,omitzero"`
	// Earliest start year of an education. Four digits.
	//
	// Set it with Value[int64] or Null.
	EducationDateFromYearGte Filter[int64] `json:"education_date_from_year_gte,omitzero"`
	// Latest end year of an education. Four digits.
	//
	// Set it with Value[int64] or Null.
	EducationDateToYearLte Filter[int64] `json:"education_date_to_year_lte,omitzero"`
	// Title of a certification.
	//
	// Set it with Value, Values or Null.
	CertificationsTitle Filter[string] `json:"certifications_title,omitzero"`
	// Earliest record creation date.
	//
	// Set it with Value or Null.
	CreatedAtGte Filter[string] `json:"created_at_gte,omitzero"`
	// Latest record creation date.
	//
	// Set it with Value or Null.
	CreatedAtLte Filter[string] `json:"created_at_lte,omitzero"`
	// Earliest record update date.
	//
	// Set it with Value or Null.
	UpdatedAtGte Filter[string] `json:"updated_at_gte,omitzero"`
	// Latest record update date.
	//
	// Set it with Value or Null.
	UpdatedAtLte Filter[string] `json:"updated_at_lte,omitzero"`
	// 1 returns only deleted profiles, 0 only profiles that are not deleted. Leave it out to get both.
	//
	// Set it with Value[int64] or Null.
	IsDeleted Filter[int64] `json:"is_deleted,omitzero"`
	// Profile headline.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeHeadline Filter[string] `json:"exclude_headline,omitzero"`
	// Skills inferred from the profile. E.g.: 'Python'.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeInferredSkills Filter[string] `json:"exclude_inferred_skills,omitzero"`
	// Two-letter ISO 3166-1 alpha-2 country code. E.g.: 'US', ['US', 'GB'].
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeLocationCountryISO2 Filter[string] `json:"exclude_location_country_iso2,omitzero"`
	// City.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeLocationCity Filter[string] `json:"exclude_location_city,omitzero"`
	// Position title of a current experience.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeActiveExperienceTitle Filter[string] `json:"exclude_active_experience_title,omitzero"`
	// Management level of the current position. E.g.: 'Senior', 'Director'.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeActiveExperienceManagementLevel Filter[string] `json:"exclude_active_experience_management_level,omitzero"`
	// Department of the current position. E.g.: 'Engineering and Technical'.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeActiveExperienceDepartment Filter[string] `json:"exclude_active_experience_department,omitzero"`
	// Company ID of the current employer.
	//
	// Set it with Value[int64] or Values[int64]; an exclude_ filter does not accept null.
	ExcludeActiveExperienceCompanyID Filter[int64] `json:"exclude_active_experience_company_id,omitzero"`
	// Name of a current employer.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeActiveExperienceCompanyName Filter[string] `json:"exclude_active_experience_company_name,omitzero"`
	// Industry of a current employer.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeActiveExperienceCompanyIndustry Filter[string] `json:"exclude_active_experience_company_industry,omitzero"`
}

// MultiSourceEmployeePreview is the MultiSourceEmployeePreview schema of the Coresignal API.
type MultiSourceEmployeePreview struct {
	ID                              *int64   `json:"id,omitempty"`
	FullName                        *string  `json:"full_name,omitempty"`
	Headline                        *string  `json:"headline,omitempty"`
	LocationFull                    *string  `json:"location_full,omitempty"`
	LocationCountry                 *string  `json:"location_country,omitempty"`
	ConnectionsCount                *int64   `json:"connections_count,omitempty"`
	FollowersCount                  *int64   `json:"followers_count,omitempty"`
	CompanyName                     *string  `json:"company_name,omitempty"`
	CompanyWebsite                  *string  `json:"company_website,omitempty"`
	CompanyIndustry                 *string  `json:"company_industry,omitempty"`
	ActiveExperienceTitle           *string  `json:"active_experience_title,omitempty"`
	ActiveExperienceDepartment      *string  `json:"active_experience_department,omitempty"`
	ActiveExperienceManagementLevel *string  `json:"active_experience_management_level,omitempty"`
	CompanyHQFullAddress            *string  `json:"company_hq_full_address,omitempty"`
	CompanyHQCountry                *string  `json:"company_hq_country,omitempty"`
	Score                           *float64 `json:"_score,omitempty"`
}

// MultiSourceEmployeeResponseModel is the MultiSourceEmployeeResponseModel schema of the Coresignal API.
type MultiSourceEmployeeResponseModel struct {
	ID                                                    *int64                                                      `json:"id,omitempty"`
	ParentID                                              *int64                                                      `json:"parent_id,omitempty"`
	CreatedAt                                             *string                                                     `json:"created_at,omitempty"`
	UpdatedAt                                             *string                                                     `json:"updated_at,omitempty"`
	CheckedAt                                             *string                                                     `json:"checked_at,omitempty"`
	ChangedAt                                             *string                                                     `json:"changed_at,omitempty"`
	ProcessedAt                                           *string                                                     `json:"processed_at,omitempty"`
	ExperienceChangeLastIdentifiedAt                      *string                                                     `json:"experience_change_last_identified_at,omitempty"`
	IsDeleted                                             *int64                                                      `json:"is_deleted,omitempty"`
	IsParent                                              *int64                                                      `json:"is_parent,omitempty"`
	PublicProfileID                                       *int64                                                      `json:"public_profile_id,omitempty"`
	ProfileScore                                          *float64                                                    `json:"profile_score,omitempty"`
	FacebookURL                                           *string                                                     `json:"facebook_url,omitempty"`
	TwitterURL                                            *string                                                     `json:"twitter_url,omitempty"`
	CrunchbaseURL                                         *string                                                     `json:"crunchbase_url,omitempty"`
	Website                                               *string                                                     `json:"website,omitempty"`
	HistoricalIDs                                         []int64                                                     `json:"historical_ids,omitempty"`
	FullName                                              *string                                                     `json:"full_name,omitempty"`
	FirstName                                             *string                                                     `json:"first_name,omitempty"`
	FirstNameInitial                                      *string                                                     `json:"first_name_initial,omitempty"`
	MiddleName                                            *string                                                     `json:"middle_name,omitempty"`
	MiddleNameInitial                                     *string                                                     `json:"middle_name_initial,omitempty"`
	LastName                                              *string                                                     `json:"last_name,omitempty"`
	LastNameInitial                                       *string                                                     `json:"last_name_initial,omitempty"`
	Headline                                              *string                                                     `json:"headline,omitempty"`
	Summary                                               *string                                                     `json:"summary,omitempty"`
	PictureURL                                            *string                                                     `json:"picture_url,omitempty"`
	LocationCountry                                       *string                                                     `json:"location_country,omitempty"`
	LocationCountryISO2                                   *string                                                     `json:"location_country_iso2,omitempty"`
	LocationCountryISO3                                   *string                                                     `json:"location_country_iso3,omitempty"`
	LocationFull                                          *string                                                     `json:"location_full,omitempty"`
	LocationRegions                                       []string                                                    `json:"location_regions,omitempty"`
	LocationCity                                          *string                                                     `json:"location_city,omitempty"`
	LocationState                                         *string                                                     `json:"location_state,omitempty"`
	LocationLatitude                                      *float64                                                    `json:"location_latitude,omitempty"`
	LocationLongitude                                     *float64                                                    `json:"location_longitude,omitempty"`
	Interests                                             []string                                                    `json:"interests,omitempty"`
	InferredSkills                                        []string                                                    `json:"inferred_skills,omitempty"`
	HistoricalSkills                                      []string                                                    `json:"historical_skills,omitempty"`
	ConnectionsCount                                      *int64                                                      `json:"connections_count,omitempty"`
	FollowersCount                                        *int64                                                      `json:"followers_count,omitempty"`
	PostFrequencyYearly                                   *float64                                                    `json:"post_frequency_yearly,omitempty"`
	PostingRecency                                        *string                                                     `json:"posting_recency,omitempty"`
	EngagementPerPost                                     *float64                                                    `json:"engagement_per_post,omitempty"`
	InfluenceScore                                        *float64                                                    `json:"influence_score,omitempty"`
	TotalPostsCount                                       *int64                                                      `json:"total_posts_count,omitempty"`
	CommentsReceivedYearly                                *int64                                                      `json:"comments_received_yearly,omitempty"`
	ReactionsReceivedYearly                               *int64                                                      `json:"reactions_received_yearly,omitempty"`
	RepostsReceivedYearly                                 *int64                                                      `json:"reposts_received_yearly,omitempty"`
	PostFrequencyChangePercentage                         *float64                                                    `json:"post_frequency_change_percentage,omitempty"`
	EngagementReceivedChangePercentage                    *float64                                                    `json:"engagement_received_change_percentage,omitempty"`
	PostActivityMonthly                                   []PostActivityMonthlyItem                                   `json:"post_activity_monthly,omitempty"`
	PostActivityMonthlyInferred                           []PostActivityMonthlyInferredItem                           `json:"post_activity_monthly_inferred,omitempty"`
	PostHashtags                                          []PostHashtagsItem                                          `json:"post_hashtags,omitempty"`
	PeopleMentioned                                       []PeopleMentionedItem                                       `json:"people_mentioned,omitempty"`
	CompaniesMentioned                                    []CompaniesMentionedItem                                    `json:"companies_mentioned,omitempty"`
	PeopleEngagedWith                                     []PeopleEngagedWithItem                                     `json:"people_engaged_with,omitempty"`
	CompaniesEngagedWith                                  []CompaniesEngagedWithItem                                  `json:"companies_engaged_with,omitempty"`
	PostCommenters                                        []PostCommentersItem                                        `json:"post_commenters,omitempty"`
	PostResharers                                         []PostResharersItem                                         `json:"post_resharers,omitempty"`
	PostReactors                                          []PostReactorsItem                                          `json:"post_reactors,omitempty"`
	Services                                              *string                                                     `json:"services,omitempty"`
	IsWorking                                             *int64                                                      `json:"is_working,omitempty"`
	ActiveExperienceCompanyID                             *int64                                                      `json:"active_experience_company_id,omitempty"`
	ActiveExperienceCompanyWebsite                        *string                                                     `json:"active_experience_company_website,omitempty"`
	ActiveExperienceCompanyShorthandName                  *string                                                     `json:"active_experience_company_shorthand_name,omitempty"`
	ActiveExperienceCompanyLogoURL                        *string                                                     `json:"active_experience_company_logo_url,omitempty"`
	ActiveExperienceTitle                                 *string                                                     `json:"active_experience_title,omitempty"`
	ActiveExperienceDescription                           *string                                                     `json:"active_experience_description,omitempty"`
	ActiveExperienceDepartment                            *string                                                     `json:"active_experience_department,omitempty"`
	ActiveExperienceManagementLevel                       *string                                                     `json:"active_experience_management_level,omitempty"`
	IsDecisionMaker                                       *int64                                                      `json:"is_decision_maker,omitempty"`
	TotalExperienceDurationMonths                         *int64                                                      `json:"total_experience_duration_months,omitempty"`
	TotalExperienceDurationMonthsBreakdownDepartment      []TotalExperienceDurationMonthsBreakdownDepartmentItem      `json:"total_experience_duration_months_breakdown_department,omitempty"`
	TotalExperienceDurationMonthsBreakdownManagementLevel []TotalExperienceDurationMonthsBreakdownManagementLevelItem `json:"total_experience_duration_months_breakdown_management_level,omitempty"`
	MonthsInManagement                                    *int64                                                      `json:"months_in_management,omitempty"`
	TenureStats                                           *TenureStats                                                `json:"tenure_stats,omitempty"`
	InternalPromotionRate                                 *InternalPromotionRate                                      `json:"internal_promotion_rate,omitempty"`
	Experience                                            []ExperienceItem                                            `json:"experience,omitempty"`
	ProjectedBaseSalaryP25                                *float64                                                    `json:"projected_base_salary_p25,omitempty"`
	ProjectedBaseSalaryMedian                             *float64                                                    `json:"projected_base_salary_median,omitempty"`
	ProjectedBaseSalaryP75                                *float64                                                    `json:"projected_base_salary_p75,omitempty"`
	ProjectedBaseSalaryPeriod                             *string                                                     `json:"projected_base_salary_period,omitempty"`
	ProjectedBaseSalaryCurrency                           *string                                                     `json:"projected_base_salary_currency,omitempty"`
	ProjectedBaseSalaryUpdatedAt                          *string                                                     `json:"projected_base_salary_updated_at,omitempty"`
	ProjectedAdditionalSalary                             []ProjectedAdditionalSalaryItem                             `json:"projected_additional_salary,omitempty"`
	ProjectedAdditionalSalaryPeriod                       *string                                                     `json:"projected_additional_salary_period,omitempty"`
	ProjectedAdditionalSalaryCurrency                     *string                                                     `json:"projected_additional_salary_currency,omitempty"`
	ProjectedAdditionalSalaryUpdatedAt                    *string                                                     `json:"projected_additional_salary_updated_at,omitempty"`
	ProjectedTotalSalaryP25                               *float64                                                    `json:"projected_total_salary_p25,omitempty"`
	ProjectedTotalSalaryMedian                            *float64                                                    `json:"projected_total_salary_median,omitempty"`
	ProjectedTotalSalaryP75                               *float64                                                    `json:"projected_total_salary_p75,omitempty"`
	ProjectedTotalSalaryPeriod                            *string                                                     `json:"projected_total_salary_period,omitempty"`
	ProjectedTotalSalaryCurrency                          *string                                                     `json:"projected_total_salary_currency,omitempty"`
	ProjectedTotalSalaryUpdatedAt                         *string                                                     `json:"projected_total_salary_updated_at,omitempty"`
	LastGraduationDate                                    *int64                                                      `json:"last_graduation_date,omitempty"`
	InstitutionRankingScore                               *float64                                                    `json:"institution_ranking_score,omitempty"`
	EducationDegrees                                      []string                                                    `json:"education_degrees,omitempty"`
	Education                                             []EducationItem                                             `json:"education,omitempty"`
	RecommendationsCount                                  *int64                                                      `json:"recommendations_count,omitempty"`
	Recommendations                                       []RecommendationsItem                                       `json:"recommendations,omitempty"`
	Activity                                              []ActivityItem                                              `json:"activity,omitempty"`
	AwardsCount                                           *int64                                                      `json:"awards_count,omitempty"`
	Awards                                                []AwardsItem                                                `json:"awards,omitempty"`
	Courses                                               []CoursesItem                                               `json:"courses,omitempty"`
	CertificationsCount                                   *int64                                                      `json:"certifications_count,omitempty"`
	Certifications                                        []CertificationsItem                                        `json:"certifications,omitempty"`
	Languages                                             []LanguageSItem                                             `json:"languages,omitempty"`
	PatentsCount                                          *int64                                                      `json:"patents_count,omitempty"`
	PatentsTopics                                         []string                                                    `json:"patents_topics,omitempty"`
	Patents                                               []PatentsItem                                               `json:"patents,omitempty"`
	PublicationsCount                                     *int64                                                      `json:"publications_count,omitempty"`
	PublicationsTopics                                    []string                                                    `json:"publications_topics,omitempty"`
	Publications                                          []PublicationSItem                                          `json:"publications,omitempty"`
	ProjectsCount                                         *int64                                                      `json:"projects_count,omitempty"`
	ProjectsTopics                                        []string                                                    `json:"projects_topics,omitempty"`
	Projects                                              []ProjectsItem                                              `json:"projects,omitempty"`
	Organizations                                         []OrganizationsItem                                         `json:"organizations,omitempty"`
	PersonalInvestments                                   []PersonalInvestmentsItem                                   `json:"personal_investments,omitempty"`
	PartnerInvestments                                    []PartnerInvestmentsItem                                    `json:"partner_investments,omitempty"`
	Exits                                                 []ExitsItem                                                 `json:"exits,omitempty"`
	Events                                                []EventsItem                                                `json:"events,omitempty"`
	GithubURL                                             *string                                                     `json:"github_url,omitempty"`
	GithubUsername                                        *string                                                     `json:"github_username,omitempty"`
	GithubMappingConfidence                               *int64                                                      `json:"github_mapping_confidence,omitempty"`
	GithubContributionsCount                              *int64                                                      `json:"github_contributions_count,omitempty"`
	GithubReposSummary                                    []GitHubReposSummaryItem                                    `json:"github_repos_summary,omitempty"`
	ProfileRootFieldChangesSummary                        []ProfileRootFieldChangesSummaryItem                        `json:"profile_root_field_changes_summary,omitempty"`
	ProfileCollectionFieldChangesSummary                  []ProfileCollectionFieldChangesSummaryItem                  `json:"profile_collection_field_changes_summary,omitempty"`
	ExperienceRecentlyStarted                             []ExperienceRecentlyStartedItem                             `json:"experience_recently_started,omitempty"`
	ExperienceRecentlyClosed                              []ExperienceRecentlyStartedItem                             `json:"experience_recently_closed,omitempty"`
}

// OrganizationsItem is the OrganizationsItem schema of the Coresignal API.
type OrganizationsItem struct {
	OrganizationName *string `json:"organization_name,omitempty"`
	Position         *string `json:"position,omitempty"`
	Description      *string `json:"description,omitempty"`
	DateFrom         *string `json:"date_from,omitempty"`
	DateFromYear     *int64  `json:"date_from_year,omitempty"`
	DateFromMonth    *int64  `json:"date_from_month,omitempty"`
	DateTo           *string `json:"date_to,omitempty"`
	DateToYear       *int64  `json:"date_to_year,omitempty"`
	DateToMonth      *int64  `json:"date_to_month,omitempty"`
	OrderInProfile   *int64  `json:"order_in_profile,omitempty"`
}

// PartnerInvestmentsItem is the PartnerInvestmentsItem schema of the Coresignal API.
type PartnerInvestmentsItem struct {
	AnnouncedDate *string `json:"announced_date,omitempty"`
	CompanyName   *string `json:"company_name,omitempty"`
	LeadInvestor  *int64  `json:"lead_investor,omitempty"`
	FundingRound  *string `json:"funding_round,omitempty"`
	AmountRaised  *int64  `json:"amount_raised,omitempty"`
	InvestorName  *string `json:"investor_name,omitempty"`
}

// PatentsItem is the PatentsItem schema of the Coresignal API.
type PatentsItem struct {
	Title          *string `json:"title,omitempty"`
	Status         *string `json:"status,omitempty"`
	Description    *string `json:"description,omitempty"`
	PatentURL      *string `json:"patent_url,omitempty"`
	Date           *string `json:"date,omitempty"`
	DateYear       *int64  `json:"date_year,omitempty"`
	DateMonth      *int64  `json:"date_month,omitempty"`
	PatentNumber   *string `json:"patent_number,omitempty"`
	OrderInProfile *int64  `json:"order_in_profile,omitempty"`
}

// PeopleEngagedWithItem is the PeopleEngagedWithItem schema of the Coresignal API.
type PeopleEngagedWithItem struct {
	ID                  *int64  `json:"id,omitempty"`
	FullName            *string `json:"full_name,omitempty"`
	ShorthandName       *string `json:"shorthand_name,omitempty"`
	ProfileURL          *string `json:"profile_url,omitempty"`
	PostsReactedCount   *int64  `json:"posts_reacted_count,omitempty"`
	PostsCommentedCount *int64  `json:"posts_commented_count,omitempty"`
	PostsRepostedCount  *int64  `json:"posts_reposted_count,omitempty"`
	LastSignalDate      *string `json:"last_signal_date,omitempty"`
	LastEngagedPostURL  *string `json:"last_engaged_post_url,omitempty"`
}

// PeopleMentionedItem is the PeopleMentionedItem schema of the Coresignal API.
type PeopleMentionedItem struct {
	ID            *int64  `json:"id,omitempty"`
	FullName      *string `json:"full_name,omitempty"`
	ShorthandName *string `json:"shorthand_name,omitempty"`
	ProfileURL    *string `json:"profile_url,omitempty"`
	MentionsCount *int64  `json:"mentions_count,omitempty"`
}

// PersonalInvestmentsItem is the PersonalInvestmentsItem schema of the Coresignal API.
type PersonalInvestmentsItem struct {
	AnnouncedDate *string `json:"announced_date,omitempty"`
	CompanyName   *string `json:"company_name,omitempty"`
	LeadInvestor  *int64  `json:"lead_investor,omitempty"`
	FundingRound  *string `json:"funding_round,omitempty"`
	AmountRaised  *int64  `json:"amount_raised,omitempty"`
}

// PostActivityMonthlyInferredItem is the PostActivityMonthlyInferredItem schema of the Coresignal API.
type PostActivityMonthlyInferredItem struct {
	Month                  *string `json:"month,omitempty"`
	PostsCount             *int64  `json:"posts_count,omitempty"`
	CommentsReceivedCount  *int64  `json:"comments_received_count,omitempty"`
	ReactionsReceivedCount *int64  `json:"reactions_received_count,omitempty"`
}

// PostActivityMonthlyItem is the PostActivityMonthlyItem schema of the Coresignal API.
type PostActivityMonthlyItem struct {
	SnapshotDate    *string `json:"snapshot_date,omitempty"`
	TotalPostsCount *int64  `json:"total_posts_count,omitempty"`
}

// PostCommentersItem is the PostCommentersItem schema of the Coresignal API.
type PostCommentersItem struct {
	ID                  *int64               `json:"id,omitempty"`
	FullName            *string              `json:"full_name,omitempty"`
	ShorthandName       *string              `json:"shorthand_name,omitempty"`
	ProfileURL          *string              `json:"profile_url,omitempty"`
	TotalCommentsCount  *int64               `json:"total_comments_count,omitempty"`
	PostsCommentedCount *int64               `json:"posts_commented_count,omitempty"`
	LastCommentedDate   *string              `json:"last_commented_date,omitempty"`
	PostsCommented      []PostsCommentedItem `json:"posts_commented,omitempty"`
}

// PostHashtagsItem is the PostHashtagsItem schema of the Coresignal API.
type PostHashtagsItem struct {
	Hashtag    *string `json:"hashtag,omitempty"`
	PostsCount *int64  `json:"posts_count,omitempty"`
}

// PostReactorsItem is the PostReactorsItem schema of the Coresignal API.
type PostReactorsItem struct {
	ID                  *int64  `json:"id,omitempty"`
	FullName            *string `json:"full_name,omitempty"`
	ShorthandName       *string `json:"shorthand_name,omitempty"`
	ProfileURL          *string `json:"profile_url,omitempty"`
	PostsReactedCount   *int64  `json:"posts_reacted_count,omitempty"`
	LastReactedPostDate *string `json:"last_reacted_post_date,omitempty"`
	LastReactedPostURL  *string `json:"last_reacted_post_url,omitempty"`
}

// PostResharersItem is the PostResharersItem schema of the Coresignal API.
type PostResharersItem struct {
	ID                  *int64  `json:"id,omitempty"`
	FullName            *string `json:"full_name,omitempty"`
	ShorthandName       *string `json:"shorthand_name,omitempty"`
	ProfileURL          *string `json:"profile_url,omitempty"`
	PostsRepostedCount  *int64  `json:"posts_reposted_count,omitempty"`
	LastRepostedDate    *string `json:"last_reposted_date,omitempty"`
	LastRepostedPostURL *string `json:"last_reposted_post_url,omitempty"`
}

// PostsCommentedItem is the PostsCommentedItem schema of the Coresignal API.
type PostsCommentedItem struct {
	PostURL       *string `json:"post_url,omitempty"`
	PostDate      *string `json:"post_date,omitempty"`
	CommentsCount *int64  `json:"comments_count,omitempty"`
}

// ProfileCollectionFieldChangesSummaryItem is the ProfileCollectionFieldChangesSummaryItem schema of the Coresignal API.
type ProfileCollectionFieldChangesSummaryItem struct {
	FieldName     *string `json:"field_name,omitempty"`
	LastChangedAt *string `json:"last_changed_at,omitempty"`
}

// ProfileRootFieldChangesSummaryItem is the ProfileRootFieldChangesSummaryItem schema of the Coresignal API.
type ProfileRootFieldChangesSummaryItem struct {
	FieldName     *string `json:"field_name,omitempty"`
	ChangeType    *string `json:"change_type,omitempty"`
	LastChangedAt *string `json:"last_changed_at,omitempty"`
}

// ProjectedAdditionalSalaryItem is the ProjectedAdditionalSalaryItem schema of the Coresignal API.
type ProjectedAdditionalSalaryItem struct {
	ProjectedAdditionalSalaryType   *string  `json:"projected_additional_salary_type,omitempty"`
	ProjectedAdditionalSalaryP25    *float64 `json:"projected_additional_salary_p25,omitempty"`
	ProjectedAdditionalSalaryMedian *float64 `json:"projected_additional_salary_median,omitempty"`
	ProjectedAdditionalSalaryP75    *float64 `json:"projected_additional_salary_p75,omitempty"`
}

// ProjectsItem is the ProjectsItem schema of the Coresignal API.
type ProjectsItem struct {
	Name           *string `json:"name,omitempty"`
	Description    *string `json:"description,omitempty"`
	ProjectURL     *string `json:"project_url,omitempty"`
	DateFrom       *string `json:"date_from,omitempty"`
	DateFromYear   *int64  `json:"date_from_year,omitempty"`
	DateFromMonth  *int64  `json:"date_from_month,omitempty"`
	DateTo         *string `json:"date_to,omitempty"`
	DateToYear     *int64  `json:"date_to_year,omitempty"`
	DateToMonth    *int64  `json:"date_to_month,omitempty"`
	OrderInProfile *int64  `json:"order_in_profile,omitempty"`
}

// PublicationSItem is the PublicationSItem schema of the Coresignal API.
type PublicationSItem struct {
	Title          *string  `json:"title,omitempty"`
	Description    *string  `json:"description,omitempty"`
	PublicationURL *string  `json:"publication_url,omitempty"`
	PublisherNames []string `json:"publisher_names,omitempty"`
	Date           *string  `json:"date,omitempty"`
	DateYear       *int64   `json:"date_year,omitempty"`
	DateMonth      *int64   `json:"date_month,omitempty"`
	OrderInProfile *int64   `json:"order_in_profile,omitempty"`
}

// RecommendationsItem is the RecommendationsItem schema of the Coresignal API.
type RecommendationsItem struct {
	Recommendation  *string `json:"recommendation,omitempty"`
	RefereeFullName *string `json:"referee_full_name,omitempty"`
	RefereeURL      *string `json:"referee_url,omitempty"`
	OrderInProfile  *int64  `json:"order_in_profile,omitempty"`
}

// TenureStats is the TenureStats schema of the Coresignal API.
type TenureStats struct {
	AvgTenureMonths *float64 `json:"avg_tenure_months,omitempty"`
	MedianTenure    *float64 `json:"median_tenure,omitempty"`
	CurrentTenure   *float64 `json:"current_tenure,omitempty"`
	LongestTenure   *float64 `json:"longest_tenure,omitempty"`
}

// TotalExperienceDurationMonthsBreakdownDepartmentItem is the TotalExperienceDurationMonthsBreakdownDepartmentItem schema of the Coresignal API.
type TotalExperienceDurationMonthsBreakdownDepartmentItem struct {
	Department                    *string `json:"department,omitempty"`
	TotalExperienceDurationMonths *int64  `json:"total_experience_duration_months,omitempty"`
}

// TotalExperienceDurationMonthsBreakdownManagementLevelItem is the TotalExperienceDurationMonthsBreakdownManagementLevelItem schema of the Coresignal API.
type TotalExperienceDurationMonthsBreakdownManagementLevelItem struct {
	ManagementLevel               *string `json:"management_level,omitempty"`
	TotalExperienceDurationMonths *int64  `json:"total_experience_duration_months,omitempty"`
}

// ActivityItem is the ActivityItem schema of the Coresignal API.
type ActivityItem struct {
	ActivityURL    *string `json:"activity_url,omitempty"`
	Title          *string `json:"title,omitempty"`
	Action         *string `json:"action,omitempty"`
	CreatedAt      *string `json:"created_at,omitempty"`
	UpdatedAt      *string `json:"updated_at,omitempty"`
	OrderInProfile *int64  `json:"order_in_profile,omitempty"`
}

// EducationItem is the EducationItem schema of the Coresignal API.
type EducationItem struct {
	ID                       *string  `json:"id,omitempty"`
	Degree                   *string  `json:"degree,omitempty"`
	Description              *string  `json:"description,omitempty"`
	InstitutionURL           *string  `json:"institution_url,omitempty"`
	InstitutionWebsite       *string  `json:"institution_website,omitempty"`
	InstitutionName          *string  `json:"institution_name,omitempty"`
	InstitutionShorthandName *string  `json:"institution_shorthand_name,omitempty"`
	InstitutionID            *int64   `json:"institution_id,omitempty"`
	InstitutionFullAddress   *string  `json:"institution_full_address,omitempty"`
	InstitutionCountryISO2   *string  `json:"institution_country_iso2,omitempty"`
	InstitutionCountryISO3   *string  `json:"institution_country_iso3,omitempty"`
	InstitutionRegions       []string `json:"institution_regions,omitempty"`
	InstitutionCity          *string  `json:"institution_city,omitempty"`
	InstitutionState         *string  `json:"institution_state,omitempty"`
	InstitutionStreet        *string  `json:"institution_street,omitempty"`
	InstitutionZipcode       *string  `json:"institution_zipcode,omitempty"`
	InstitutionLogoURL       *string  `json:"institution_logo_url,omitempty"`
	DateFromYear             *int64   `json:"date_from_year,omitempty"`
	DateToYear               *int64   `json:"date_to_year,omitempty"`
	ActivitiesAndSocieties   *string  `json:"activities_and_societies,omitempty"`
	CreatedAt                *string  `json:"created_at,omitempty"`
	UpdatedAt                *string  `json:"updated_at,omitempty"`
	OrderInProfile           *int64   `json:"order_in_profile,omitempty"`
}

// ExperienceItem is the ExperienceItem schema of the Coresignal API.
type ExperienceItem struct {
	ID                                          *string                  `json:"id,omitempty"`
	ActiveExperience                            *int64                   `json:"active_experience,omitempty"`
	PositionTitle                               *string                  `json:"position_title,omitempty"`
	Department                                  *string                  `json:"department,omitempty"`
	ManagementLevel                             *string                  `json:"management_level,omitempty"`
	Location                                    *string                  `json:"location,omitempty"`
	City                                        *string                  `json:"city,omitempty"`
	State                                       *string                  `json:"state,omitempty"`
	Country                                     *string                  `json:"country,omitempty"`
	Latitude                                    *float64                 `json:"latitude,omitempty"`
	Longitude                                   *float64                 `json:"longitude,omitempty"`
	Description                                 *string                  `json:"description,omitempty"`
	DateFrom                                    *string                  `json:"date_from,omitempty"`
	DateFromYear                                *int64                   `json:"date_from_year,omitempty"`
	DateFromMonth                               *int64                   `json:"date_from_month,omitempty"`
	DateTo                                      *string                  `json:"date_to,omitempty"`
	DateToYear                                  *int64                   `json:"date_to_year,omitempty"`
	DateToMonth                                 *int64                   `json:"date_to_month,omitempty"`
	DurationMonths                              *int64                   `json:"duration_months,omitempty"`
	CompanyID                                   *int64                   `json:"company_id,omitempty"`
	CompanyName                                 *string                  `json:"company_name,omitempty"`
	CompanyShorthandName                        *string                  `json:"company_shorthand_name,omitempty"`
	CompanyType                                 *string                  `json:"company_type,omitempty"`
	CompanyFoundedYear                          *int64                   `json:"company_founded_year,omitempty"`
	CompanyFollowersCount                       *int64                   `json:"company_followers_count,omitempty"`
	CompanyWebsite                              *string                  `json:"company_website,omitempty"`
	CompanyFacebookURL                          []string                 `json:"company_facebook_url,omitempty"`
	CompanyTwitterURL                           []string                 `json:"company_twitter_url,omitempty"`
	CompanyLogoURL                              *string                  `json:"company_logo_url,omitempty"`
	CompanySizeRange                            *string                  `json:"company_size_range,omitempty"`
	CompanyEmployeesCount                       *int64                   `json:"company_employees_count,omitempty"`
	CompanyIndustry                             *string                  `json:"company_industry,omitempty"`
	CompanyCategoriesAndKeywords                []string                 `json:"company_categories_and_keywords,omitempty"`
	CompanyAnnualRevenueSource5                 *int64                   `json:"company_annual_revenue_source_5,omitempty"`
	CompanyAnnualRevenueCurrencySource5         *string                  `json:"company_annual_revenue_currency_source_5,omitempty"`
	CompanyAnnualRevenueSource1                 *float64                 `json:"company_annual_revenue_source_1,omitempty"`
	CompanyAnnualRevenueCurrencySource1         *string                  `json:"company_annual_revenue_currency_source_1,omitempty"`
	CompanyEmployeesCountChangeYearlyPercentage *float64                 `json:"company_employees_count_change_yearly_percentage,omitempty"`
	CompanyLastFundingRoundDate                 *string                  `json:"company_last_funding_round_date,omitempty"`
	CompanyLastFundingRoundAmountRaised         *int64                   `json:"company_last_funding_round_amount_raised,omitempty"`
	CompanyHQFullAddress                        *string                  `json:"company_hq_full_address,omitempty"`
	CompanyHQCountry                            *string                  `json:"company_hq_country,omitempty"`
	CompanyHQRegions                            []string                 `json:"company_hq_regions,omitempty"`
	CompanyHQCountryISO2                        *string                  `json:"company_hq_country_iso2,omitempty"`
	CompanyHQCountryISO3                        *string                  `json:"company_hq_country_iso3,omitempty"`
	CompanyHQCity                               *string                  `json:"company_hq_city,omitempty"`
	CompanyHQState                              *string                  `json:"company_hq_state,omitempty"`
	CompanyHQStreet                             *string                  `json:"company_hq_street,omitempty"`
	CompanyHQZipcode                            *string                  `json:"company_hq_zipcode,omitempty"`
	CompanyLastUpdatedAt                        *string                  `json:"company_last_updated_at,omitempty"`
	CompanyStockTicker                          []CompanyStockTickerItem `json:"company_stock_ticker,omitempty"`
	CompanyIsB2B                                *int64                   `json:"company_is_b2b,omitempty"`
	CompanyBusinessAreas                        []string                 `json:"company_business_areas,omitempty"`
	CompanyOfferings                            []string                 `json:"company_offerings,omitempty"`
	CompanyIsSaas                               *int64                   `json:"company_is_saas,omitempty"`
	CompanyBusinessModel                        []string                 `json:"company_business_model,omitempty"`
	CreatedAt                                   *string                  `json:"created_at,omitempty"`
	UpdatedAt                                   *string                  `json:"updated_at,omitempty"`
	OrderInProfile                              *int64                   `json:"order_in_profile,omitempty"`
}

// MultiSourceEmployeeBundle is the MultiSourceEmployeeBundle schema of the Coresignal API. Its values are the constants below.
type MultiSourceEmployeeBundle string

// The values of MultiSourceEmployeeBundle.
const (
	MultiSourceEmployeeBundleCareerIntelligence  MultiSourceEmployeeBundle = "career_intelligence"
	MultiSourceEmployeeBundleCoreEmployeeData    MultiSourceEmployeeBundle = "core_employee_data"
	MultiSourceEmployeeBundleEmployerInformation MultiSourceEmployeeBundle = "employer_information"
	MultiSourceEmployeeBundleSocialInfluence     MultiSourceEmployeeBundle = "social_influence"
)
