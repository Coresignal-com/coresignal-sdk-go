// Code generated from the public Coresignal API specification. DO NOT EDIT.

package coresignal

// AcquiredBySummary is the AcquiredBySummary schema of the Coresignal API.
type AcquiredBySummary struct {
	AcquirerName  *string `json:"acquirer_name,omitempty"`
	AnnouncedDate *string `json:"announced_date,omitempty"`
	Price         *int64  `json:"price,omitempty"`
	Currency      *string `json:"currency,omitempty"`
}

// AcquisitionListSource1Item is the AcquisitionListSource1Item schema of the Coresignal API.
type AcquisitionListSource1Item struct {
	AcquireeName  *string `json:"acquiree_name,omitempty"`
	AnnouncedDate *string `json:"announced_date,omitempty"`
	Price         *string `json:"price,omitempty"`
	Currency      *string `json:"currency,omitempty"`
}

// AcquisitionListSource2Item is the AcquisitionListSource2Item schema of the Coresignal API.
type AcquisitionListSource2Item struct {
	AcquireeName  *string `json:"acquiree_name,omitempty"`
	AnnouncedDate *string `json:"announced_date,omitempty"`
	Price         *int64  `json:"price,omitempty"`
	Currency      *string `json:"currency,omitempty"`
}

// AcquisitionListSource5Item is the AcquisitionListSource5Item schema of the Coresignal API.
type AcquisitionListSource5Item struct {
	AcquireeName  *string `json:"acquiree_name,omitempty"`
	AnnouncedDate *string `json:"announced_date,omitempty"`
	Price         *string `json:"price,omitempty"`
	Currency      *string `json:"currency,omitempty"`
}

// ActiveJobPostingsCountByMonthItem is the ActiveJobPostingsCountByMonthItem schema of the Coresignal API.
type ActiveJobPostingsCountByMonthItem struct {
	ActiveJobPostingsCount *int64  `json:"active_job_postings_count,omitempty"`
	Date                   *string `json:"date,omitempty"`
}

// ActiveJobPostingsCountChange is the ActiveJobPostingsCountChange schema of the Coresignal API.
type ActiveJobPostingsCountChange struct {
	Current                   *int64   `json:"current,omitempty"`
	ChangeMonthly             *int64   `json:"change_monthly,omitempty"`
	ChangeMonthlyPercentage   *float64 `json:"change_monthly_percentage,omitempty"`
	ChangeQuarterly           *int64   `json:"change_quarterly,omitempty"`
	ChangeQuarterlyPercentage *float64 `json:"change_quarterly_percentage,omitempty"`
	ChangeYearly              *int64   `json:"change_yearly,omitempty"`
	ChangeYearlyPercentage    *float64 `json:"change_yearly_percentage,omitempty"`
}

// ActiveJobPostingsItem is the ActiveJobPostingsItem schema of the Coresignal API.
type ActiveJobPostingsItem struct {
	JobPostingID    *int64  `json:"job_posting_id,omitempty"`
	JobPostingTitle *string `json:"job_posting_title,omitempty"`
}

// AdditionalPayItem is the AdditionalPayItem schema of the Coresignal API.
type AdditionalPayItem struct {
	Title               *string                   `json:"title,omitempty"`
	AdditionalPayValues []AdditionalPayValuesItem `json:"additional_pay_values,omitempty"`
	Currency            *string                   `json:"currency,omitempty"`
	PayPeriod           *string                   `json:"pay_period,omitempty"`
	SalaryUpdatedAt     *string                   `json:"salary_updated_at,omitempty"`
}

// AdditionalPayValuesItem is the AdditionalPayValuesItem schema of the Coresignal API.
type AdditionalPayValuesItem struct {
	AdditionalPayP25    *float64 `json:"additional_pay_p25,omitempty"`
	AdditionalPayMedian *float64 `json:"additional_pay_median,omitempty"`
	AdditionalPayP75    *float64 `json:"additional_pay_p75,omitempty"`
	AdditionalPayType   *string  `json:"additional_pay_type,omitempty"`
}

// AffiliatedPagesItem is the AffiliatedPagesItem schema of the Coresignal API.
type AffiliatedPagesItem struct {
	ID                  *string `json:"id,omitempty"`
	AffiliatedCompanyID *int64  `json:"affiliated_company_id,omitempty"`
	URL                 *string `json:"url,omitempty"`
	Name                *string `json:"name,omitempty"`
	Location            *string `json:"location,omitempty"`
	Industry            *string `json:"industry,omitempty"`
}

// AvgTenureByDepartmentMonths is the AvgTenureByDepartmentMonths schema of the Coresignal API.
type AvgTenureByDepartmentMonths struct {
	Medical           *float64 `json:"medical,omitempty"`
	Sales             *float64 `json:"sales,omitempty"`
	HR                *float64 `json:"hr,omitempty"`
	Legal             *float64 `json:"legal,omitempty"`
	Marketing         *float64 `json:"marketing,omitempty"`
	Finance           *float64 `json:"finance,omitempty"`
	Technical         *float64 `json:"technical,omitempty"`
	Consulting        *float64 `json:"consulting,omitempty"`
	Operations        *float64 `json:"operations,omitempty"`
	Product           *float64 `json:"product,omitempty"`
	GeneralManagement *float64 `json:"general_management,omitempty"`
	Administrative    *float64 `json:"administrative,omitempty"`
	CustomerService   *float64 `json:"customer_service,omitempty"`
	ProjectManagement *float64 `json:"project_management,omitempty"`
	Design            *float64 `json:"design,omitempty"`
	Research          *float64 `json:"research,omitempty"`
	Trades            *float64 `json:"trades,omitempty"`
	RealEstate        *float64 `json:"real_estate,omitempty"`
	Education         *float64 `json:"education,omitempty"`
	OtherDepartment   *float64 `json:"other_department,omitempty"`
}

// AvgTenureBySeniorityMonths is the AvgTenureBySeniorityMonths schema of the Coresignal API.
type AvgTenureBySeniorityMonths struct {
	Owner           *float64 `json:"owner,omitempty"`
	Founder         *float64 `json:"founder,omitempty"`
	Clevel          *float64 `json:"clevel,omitempty"`
	Partner         *float64 `json:"partner,omitempty"`
	VP              *float64 `json:"vp,omitempty"`
	Head            *float64 `json:"head,omitempty"`
	Director        *float64 `json:"director,omitempty"`
	Manager         *float64 `json:"manager,omitempty"`
	Senior          *float64 `json:"senior,omitempty"`
	Intern          *float64 `json:"intern,omitempty"`
	Specialist      *float64 `json:"specialist,omitempty"`
	OtherManagement *float64 `json:"other_management,omitempty"`
}

// BaseSalaryItem is the BaseSalaryItem schema of the Coresignal API.
type BaseSalaryItem struct {
	Title           *string  `json:"title,omitempty"`
	SalaryP25       *float64 `json:"salary_p25,omitempty"`
	SalaryMedian    *float64 `json:"salary_median,omitempty"`
	SalaryP75       *float64 `json:"salary_p75,omitempty"`
	Currency        *string  `json:"currency,omitempty"`
	PayPeriod       *string  `json:"pay_period,omitempty"`
	SalaryUpdatedAt *string  `json:"salary_updated_at,omitempty"`
}

// CompanyLocationsFullItem is the CompanyLocationsFullItem schema of the Coresignal API.
type CompanyLocationsFullItem struct {
	LocationAddress *string                           `json:"location_address,omitempty"`
	IsPrimary       *int64                            `json:"is_primary,omitempty"`
	City            *string                           `json:"city,omitempty"`
	State           *string                           `json:"state,omitempty"`
	Street          *string                           `json:"street,omitempty"`
	ZipCode         *string                           `json:"zip_code,omitempty"`
	Latitude        *float64                          `json:"latitude,omitempty"`
	Longitude       *float64                          `json:"longitude,omitempty"`
	Country         *string                           `json:"country,omitempty"`
	CountryISO2     *string                           `json:"country_iso_2,omitempty"`
	CountryISO3     *string                           `json:"country_iso_3,omitempty"`
	Regions         []CompanyLocationsFullRegionsItem `json:"regions,omitempty"`
}

// CompanyLocationsFullRegionsItem is the CompanyLocationsFullRegionsItem schema of the Coresignal API.
type CompanyLocationsFullRegionsItem struct {
	Region *string `json:"region,omitempty"`
}

// CompanyUpdatesItem is the CompanyUpdatesItem schema of the Coresignal API.
type CompanyUpdatesItem struct {
	Followers                  *int64  `json:"followers,omitempty"`
	Date                       *string `json:"date,omitempty"`
	Description                *string `json:"description,omitempty"`
	ReactionsCount             *int64  `json:"reactions_count,omitempty"`
	CommentsCount              *int64  `json:"comments_count,omitempty"`
	ResharedPostAuthor         *string `json:"reshared_post_author,omitempty"`
	ResharedPostAuthorURL      *string `json:"reshared_post_author_url,omitempty"`
	ResharedPostAuthorHeadline *string `json:"reshared_post_author_headline,omitempty"`
	ResharedPostDescription    *string `json:"reshared_post_description,omitempty"`
	ResharedPostFollowers      *int64  `json:"reshared_post_followers,omitempty"`
	ResharedPostDate           *string `json:"reshared_post_date,omitempty"`
}

// CompetitorsItem is the CompetitorsItem schema of the Coresignal API.
type CompetitorsItem struct {
	CompanyName     *string `json:"company_name,omitempty"`
	SimilarityScore *int64  `json:"similarity_score,omitempty"`
}

// CompetitorsWebsitesItem is the CompetitorsWebsitesItem schema of the Coresignal API.
type CompetitorsWebsitesItem struct {
	Website                   *string `json:"website,omitempty"`
	SimilarityScore           *int64  `json:"similarity_score,omitempty"`
	TotalWebsiteVisitsMonthly *int64  `json:"total_website_visits_monthly,omitempty"`
	Category                  *string `json:"category,omitempty"`
	RankCategory              *int64  `json:"rank_category,omitempty"`
}

// DeparturesCountByMonthItem is the DeparturesCountByMonthItem schema of the Coresignal API.
type DeparturesCountByMonthItem struct {
	DeparturesCount *int64  `json:"departures_count,omitempty"`
	Date            *string `json:"date,omitempty"`
}

// EmployeeAttritionRateByMonthItem is the EmployeeAttritionRateByMonthItem schema of the Coresignal API.
type EmployeeAttritionRateByMonthItem struct {
	EmployeeAttritionRate *float64 `json:"employee_attrition_rate,omitempty"`
	Date                  *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreAggregatedByMonthItem is the EmployeeReviewsScoreAggregatedByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreAggregatedByMonthItem struct {
	AggregatedScore *float64 `json:"aggregated_score,omitempty"`
	Date            *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreAggregatedChange is the EmployeeReviewsScoreAggregatedChange schema of the Coresignal API.
type EmployeeReviewsScoreAggregatedChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreBreakdown is the EmployeeReviewsScoreBreakdown schema of the Coresignal API.
type EmployeeReviewsScoreBreakdown struct {
	BusinessOutlook      *float64 `json:"business_outlook,omitempty"`
	CareerOpportunities  *float64 `json:"career_opportunities,omitempty"`
	CEOApproval          *float64 `json:"ceo_approval,omitempty"`
	CompensationBenefits *float64 `json:"compensation_benefits,omitempty"`
	CultureValues        *float64 `json:"culture_values,omitempty"`
	DiversityInclusion   *float64 `json:"diversity_inclusion,omitempty"`
	Recommend            *float64 `json:"recommend,omitempty"`
	SeniorManagement     *float64 `json:"senior_management,omitempty"`
	WorkLifeBalance      *float64 `json:"work_life_balance,omitempty"`
}

// EmployeeReviewsScoreBusinessOutlookByMonthItem is the EmployeeReviewsScoreBusinessOutlookByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreBusinessOutlookByMonthItem struct {
	BusinessOutlookScore *float64 `json:"business_outlook_score,omitempty"`
	Date                 *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreBusinessOutlookChange is the EmployeeReviewsScoreBusinessOutlookChange schema of the Coresignal API.
type EmployeeReviewsScoreBusinessOutlookChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreCareerOpportunitiesByMonthItem is the EmployeeReviewsScoreCareerOpportunitiesByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreCareerOpportunitiesByMonthItem struct {
	CareerOpportunitiesScore *float64 `json:"career_opportunities_score,omitempty"`
	Date                     *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreCareerOpportunitiesChange is the EmployeeReviewsScoreCareerOpportunitiesChange schema of the Coresignal API.
type EmployeeReviewsScoreCareerOpportunitiesChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreCEOApprovalByMonthItem is the EmployeeReviewsScoreCeoApprovalByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreCEOApprovalByMonthItem struct {
	CEOApprovalScore *float64 `json:"ceo_approval_score,omitempty"`
	Date             *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreCEOApprovalChange is the EmployeeReviewsScoreCeoApprovalChange schema of the Coresignal API.
type EmployeeReviewsScoreCEOApprovalChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreCompensationBenefitsByMonthItem is the EmployeeReviewsScoreCompensationBenefitsByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreCompensationBenefitsByMonthItem struct {
	CompensationBenefitsScore *float64 `json:"compensation_benefits_score,omitempty"`
	Date                      *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreCompensationBenefitsChange is the EmployeeReviewsScoreCompensationBenefitsChange schema of the Coresignal API.
type EmployeeReviewsScoreCompensationBenefitsChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreCultureValuesByMonthItem is the EmployeeReviewsScoreCultureValuesByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreCultureValuesByMonthItem struct {
	CultureValuesScore *float64 `json:"culture_values_score,omitempty"`
	Date               *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreCultureValuesChange is the EmployeeReviewsScoreCultureValuesChange schema of the Coresignal API.
type EmployeeReviewsScoreCultureValuesChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreDistribution is the EmployeeReviewsScoreDistribution schema of the Coresignal API.
type EmployeeReviewsScoreDistribution struct {
	Score1 *float64 `json:"score_1,omitempty"`
	Score2 *float64 `json:"score_2,omitempty"`
	Score3 *float64 `json:"score_3,omitempty"`
	Score4 *float64 `json:"score_4,omitempty"`
	Score5 *float64 `json:"score_5,omitempty"`
}

// EmployeeReviewsScoreDiversityInclusionByMonthItem is the EmployeeReviewsScoreDiversityInclusionByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreDiversityInclusionByMonthItem struct {
	DiversityInclusionScore *float64 `json:"diversity_inclusion_score,omitempty"`
	Date                    *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreDiversityInclusionChange is the EmployeeReviewsScoreDiversityInclusionChange schema of the Coresignal API.
type EmployeeReviewsScoreDiversityInclusionChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreRecommendByMonthItem is the EmployeeReviewsScoreRecommendByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreRecommendByMonthItem struct {
	RecommendScore *float64 `json:"recommend_score,omitempty"`
	Date           *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreRecommendChange is the EmployeeReviewsScoreRecommendChange schema of the Coresignal API.
type EmployeeReviewsScoreRecommendChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreSeniorManagementByMonthItem is the EmployeeReviewsScoreSeniorManagementByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreSeniorManagementByMonthItem struct {
	SeniorManagementScore *float64 `json:"senior_management_score,omitempty"`
	Date                  *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreSeniorManagementChange is the EmployeeReviewsScoreSeniorManagementChange schema of the Coresignal API.
type EmployeeReviewsScoreSeniorManagementChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeeReviewsScoreWorkLifeBalanceByMonthItem is the EmployeeReviewsScoreWorkLifeBalanceByMonthItem schema of the Coresignal API.
type EmployeeReviewsScoreWorkLifeBalanceByMonthItem struct {
	WorkLifeBalanceScore *float64 `json:"work_life_balance_score,omitempty"`
	Date                 *string  `json:"date,omitempty"`
}

// EmployeeReviewsScoreWorkLifeBalanceChange is the EmployeeReviewsScoreWorkLifeBalanceChange schema of the Coresignal API.
type EmployeeReviewsScoreWorkLifeBalanceChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// EmployeesCountBreakdownByDepartment is the EmployeesCountBreakdownByDepartment schema of the Coresignal API.
type EmployeesCountBreakdownByDepartment struct {
	EmployeesCountMedical           *int64 `json:"employees_count_medical,omitempty"`
	EmployeesCountSales             *int64 `json:"employees_count_sales,omitempty"`
	EmployeesCountHR                *int64 `json:"employees_count_hr,omitempty"`
	EmployeesCountLegal             *int64 `json:"employees_count_legal,omitempty"`
	EmployeesCountMarketing         *int64 `json:"employees_count_marketing,omitempty"`
	EmployeesCountFinance           *int64 `json:"employees_count_finance,omitempty"`
	EmployeesCountTechnical         *int64 `json:"employees_count_technical,omitempty"`
	EmployeesCountConsulting        *int64 `json:"employees_count_consulting,omitempty"`
	EmployeesCountOperations        *int64 `json:"employees_count_operations,omitempty"`
	EmployeesCountProduct           *int64 `json:"employees_count_product,omitempty"`
	EmployeesCountGeneralManagement *int64 `json:"employees_count_general_management,omitempty"`
	EmployeesCountAdministrative    *int64 `json:"employees_count_administrative,omitempty"`
	EmployeesCountCustomerService   *int64 `json:"employees_count_customer_service,omitempty"`
	EmployeesCountProjectManagement *int64 `json:"employees_count_project_management,omitempty"`
	EmployeesCountDesign            *int64 `json:"employees_count_design,omitempty"`
	EmployeesCountResearch          *int64 `json:"employees_count_research,omitempty"`
	EmployeesCountTrades            *int64 `json:"employees_count_trades,omitempty"`
	EmployeesCountRealEstate        *int64 `json:"employees_count_real_estate,omitempty"`
	EmployeesCountEducation         *int64 `json:"employees_count_education,omitempty"`
	EmployeesCountOtherDepartment   *int64 `json:"employees_count_other_department,omitempty"`
}

// EmployeesCountBreakdownByDepartmentByMonthItem is the EmployeesCountBreakdownByDepartmentByMonthItem schema of the Coresignal API.
type EmployeesCountBreakdownByDepartmentByMonthItem struct {
	EmployeesCountBreakdownByDepartment *EmployeesCountBreakdownByDepartment `json:"employees_count_breakdown_by_department,omitempty"`
	Date                                *string                              `json:"date,omitempty"`
}

// EmployeesCountBreakdownByRegion is the EmployeesCountBreakdownByRegion schema of the Coresignal API.
type EmployeesCountBreakdownByRegion struct {
	EmployeesCountEasternEurope       *int64 `json:"employees_count_eastern_europe,omitempty"`
	EmployeesCountLatinAmerica        *int64 `json:"employees_count_latin_america,omitempty"`
	EmployeesCountSouthernEurope      *int64 `json:"employees_count_southern_europe,omitempty"`
	EmployeesCountSubSaharanAfrica    *int64 `json:"employees_count_sub_saharan_africa,omitempty"`
	EmployeesCountCentralAsia         *int64 `json:"employees_count_central_asia,omitempty"`
	EmployeesCountNorthernAmerica     *int64 `json:"employees_count_northern_america,omitempty"`
	EmployeesCountAustraliaNewZealand *int64 `json:"employees_count_australia_new_zealand,omitempty"`
	EmployeesCountNorthernEurope      *int64 `json:"employees_count_northern_europe,omitempty"`
	EmployeesCountSouthEasternAsia    *int64 `json:"employees_count_south_eastern_asia,omitempty"`
	EmployeesCountPolynesia           *int64 `json:"employees_count_polynesia,omitempty"`
	EmployeesCountSouthernAsia        *int64 `json:"employees_count_southern_asia,omitempty"`
	EmployeesCountNorthernAfrica      *int64 `json:"employees_count_northern_africa,omitempty"`
	EmployeesCountMelanesia           *int64 `json:"employees_count_melanesia,omitempty"`
	EmployeesCountWesternEurope       *int64 `json:"employees_count_western_europe,omitempty"`
	EmployeesCountWesternAsia         *int64 `json:"employees_count_western_asia,omitempty"`
	EmployeesCountEasternAsia         *int64 `json:"employees_count_eastern_asia,omitempty"`
	EmployeesCountMicronesia          *int64 `json:"employees_count_micronesia,omitempty"`
	EmployeesCountUnknown             *int64 `json:"employees_count_unknown,omitempty"`
}

// EmployeesCountBreakdownByRegionByMonthItem is the EmployeesCountBreakdownByRegionByMonthItem schema of the Coresignal API.
type EmployeesCountBreakdownByRegionByMonthItem struct {
	EmployeesCountBreakdownByRegion *EmployeesCountBreakdownByRegion `json:"employees_count_breakdown_by_region,omitempty"`
	Date                            *string                          `json:"date,omitempty"`
}

// EmployeesCountBreakdownBySeniority is the EmployeesCountBreakdownBySeniority schema of the Coresignal API.
type EmployeesCountBreakdownBySeniority struct {
	EmployeesCountOwner           *int64 `json:"employees_count_owner,omitempty"`
	EmployeesCountFounder         *int64 `json:"employees_count_founder,omitempty"`
	EmployeesCountClevel          *int64 `json:"employees_count_clevel,omitempty"`
	EmployeesCountPartner         *int64 `json:"employees_count_partner,omitempty"`
	EmployeesCountVP              *int64 `json:"employees_count_vp,omitempty"`
	EmployeesCountHead            *int64 `json:"employees_count_head,omitempty"`
	EmployeesCountDirector        *int64 `json:"employees_count_director,omitempty"`
	EmployeesCountManager         *int64 `json:"employees_count_manager,omitempty"`
	EmployeesCountSenior          *int64 `json:"employees_count_senior,omitempty"`
	EmployeesCountIntern          *int64 `json:"employees_count_intern,omitempty"`
	EmployeesCountSpecialist      *int64 `json:"employees_count_specialist,omitempty"`
	EmployeesCountOtherManagement *int64 `json:"employees_count_other_management,omitempty"`
}

// EmployeesCountBreakdownBySeniorityByMonthItem is the EmployeesCountBreakdownBySeniorityByMonthItem schema of the Coresignal API.
type EmployeesCountBreakdownBySeniorityByMonthItem struct {
	EmployeesCountBreakdownBySeniority *EmployeesCountBreakdownBySeniority `json:"employees_count_breakdown_by_seniority,omitempty"`
	Date                               *string                             `json:"date,omitempty"`
}

// EmployeesCountByCountry is the EmployeesCountByCountry schema of the Coresignal API.
type EmployeesCountByCountry struct {
	Country       *string `json:"country,omitempty"`
	EmployeeCount *int64  `json:"employee_count,omitempty"`
}

// EmployeesCountByCountryByMonthItem is the EmployeesCountByCountryByMonthItem schema of the Coresignal API.
type EmployeesCountByCountryByMonthItem struct {
	EmployeesCountByCountry []EmployeesCountByCountry `json:"employees_count_by_country,omitempty"`
	Date                    *string                   `json:"date,omitempty"`
}

// EmployeesCountByMonthItem is the EmployeesCountByMonthItem schema of the Coresignal API.
type EmployeesCountByMonthItem struct {
	EmployeesCount *int64  `json:"employees_count,omitempty"`
	Date           *string `json:"date,omitempty"`
}

// EmployeesCountChange is the EmployeesCountChange schema of the Coresignal API.
type EmployeesCountChange struct {
	Current                   *int64   `json:"current,omitempty"`
	ChangeMonthly             *int64   `json:"change_monthly,omitempty"`
	ChangeMonthlyPercentage   *float64 `json:"change_monthly_percentage,omitempty"`
	ChangeQuarterly           *int64   `json:"change_quarterly,omitempty"`
	ChangeQuarterlyPercentage *float64 `json:"change_quarterly_percentage,omitempty"`
	ChangeYearly              *int64   `json:"change_yearly,omitempty"`
	ChangeYearlyPercentage    *float64 `json:"change_yearly_percentage,omitempty"`
}

// EmployeesCountInferredByMonthItem is the EmployeesCountInferredByMonthItem schema of the Coresignal API.
type EmployeesCountInferredByMonthItem struct {
	EmployeesCountInferred *int64  `json:"employees_count_inferred,omitempty"`
	Date                   *string `json:"date,omitempty"`
}

// FeaturedEmployeesItem is the FeaturedEmployeesItem schema of the Coresignal API.
type FeaturedEmployeesItem struct {
	ID         *string `json:"id,omitempty"`
	FullName   *string `json:"full_name,omitempty"`
	Headline   *string `json:"headline,omitempty"`
	ProfileURL *string `json:"profile_url,omitempty"`
}

// FundingRoundsItem is the FundingRoundsItem schema of the Coresignal API.
type FundingRoundsItem struct {
	Type                 *string         `json:"type,omitempty"`
	AnnouncedDate        *string         `json:"announced_date,omitempty"`
	Investors            []InvestorsItem `json:"investors,omitempty"`
	AmountRaised         *int64          `json:"amount_raised,omitempty"`
	AmountRaisedCurrency *string         `json:"amount_raised_currency,omitempty"`
	NumInvestors         *int64          `json:"num_investors,omitempty"`
	NumPartners          *int64          `json:"num_partners,omitempty"`
}

// IncomeStatementsItem is the IncomeStatementsItem schema of the Coresignal API.
type IncomeStatementsItem struct {
	CostOfGoodsSold         *float64 `json:"cost_of_goods_sold,omitempty"`
	CostOfGoodsSoldCurrency *string  `json:"cost_of_goods_sold_currency,omitempty"`
	EBIT                    *float64 `json:"ebit,omitempty"`
	EBITDA                  *float64 `json:"ebitda,omitempty"`
	EBITDAMargin            *float64 `json:"ebitda_margin,omitempty"`
	EBITMargin              *float64 `json:"ebit_margin,omitempty"`
	EarningsPerShare        *float64 `json:"earnings_per_share,omitempty"`
	GrossProfit             *float64 `json:"gross_profit,omitempty"`
	GrossProfitMargin       *float64 `json:"gross_profit_margin,omitempty"`
	IncomeTaxExpense        *float64 `json:"income_tax_expense,omitempty"`
	InterestExpense         *float64 `json:"interest_expense,omitempty"`
	InterestIncome          *float64 `json:"interest_income,omitempty"`
	NetIncome               *float64 `json:"net_income,omitempty"`
	PeriodDisplayEndDate    *string  `json:"period_display_end_date,omitempty"`
	PeriodEndDate           *string  `json:"period_end_date,omitempty"`
	PeriodType              *string  `json:"period_type,omitempty"`
	PreTaxProfit            *float64 `json:"pre_tax_profit,omitempty"`
	Revenue                 *float64 `json:"revenue,omitempty"`
	TotalOperatingExpense   *float64 `json:"total_operating_expense,omitempty"`
}

// InvestorsItem is the InvestorsItem schema of the Coresignal API.
type InvestorsItem struct {
	Name               *string                  `json:"name,omitempty"`
	EntityID           *int64                   `json:"entity_id,omitempty"`
	Entity             *string                  `json:"entity,omitempty"`
	IsLead             *bool                    `json:"is_lead,omitempty"`
	PartnerIdentifiers []PartnerIdentifiersItem `json:"partner_identifiers,omitempty"`
}

// KeyEmployeeChangeEventsItem is the KeyEmployeeChangeEventsItem schema of the Coresignal API.
type KeyEmployeeChangeEventsItem struct {
	EmployeeChangeEventName *string `json:"employee_change_event_name,omitempty"`
	EmployeeChangeEventDate *string `json:"employee_change_event_date,omitempty"`
	EmployeeChangeEventURL  *string `json:"employee_change_event_url,omitempty"`
}

// KeyExecutiveArrivalsItem is the KeyExecutiveArrivalsItem schema of the Coresignal API.
type KeyExecutiveArrivalsItem struct {
	ParentID            *int64  `json:"parent_id,omitempty"`
	MemberFullName      *string `json:"member_full_name,omitempty"`
	MemberPositionTitle *string `json:"member_position_title,omitempty"`
	ArrivalDate         *string `json:"arrival_date,omitempty"`
}

// KeyExecutiveDeparturesItem is the KeyExecutiveDeparturesItem schema of the Coresignal API.
type KeyExecutiveDeparturesItem struct {
	ParentID            *int64  `json:"parent_id,omitempty"`
	MemberFullName      *string `json:"member_full_name,omitempty"`
	MemberPositionTitle *string `json:"member_position_title,omitempty"`
	DepartureDate       *string `json:"departure_date,omitempty"`
}

// KeyExecutivesItem is the KeyExecutivesItem schema of the Coresignal API.
type KeyExecutivesItem struct {
	ParentID            *int64  `json:"parent_id,omitempty"`
	MemberFullName      *string `json:"member_full_name,omitempty"`
	MemberPositionTitle *string `json:"member_position_title,omitempty"`
}

// LastFundingRound is the LastFundingRound schema of the Coresignal API.
type LastFundingRound struct {
	Type                 *string         `json:"type,omitempty"`
	AnnouncedDate        *string         `json:"announced_date,omitempty"`
	Investors            []InvestorsItem `json:"investors,omitempty"`
	AmountRaised         *int64          `json:"amount_raised,omitempty"`
	AmountRaisedCurrency *string         `json:"amount_raised_currency,omitempty"`
	NumInvestors         *int64          `json:"num_investors,omitempty"`
	NumPartners          *int64          `json:"num_partners,omitempty"`
}

// MultiSourceCompanyFilters is the MultiSourceCompanyFilters schema of the Coresignal API. Set the fields to send; a field left unset is not sent.
type MultiSourceCompanyFilters struct {
	// Company name. Searches the name, its aliases and the legal name.
	//
	// Set it with Value, Values or Null.
	Name Filter[string] `json:"name,omitzero"`
	// Company name, matched whole and case sensitive.
	//
	// Set it with Value, Values or Null.
	ExactName Filter[string] `json:"exact_name,omitzero"`
	// Company website. Searches the URL, its domain and known aliases.
	//
	// Set it with Value, Values or Null.
	Website Filter[string] `json:"website,omitzero"`
	// Company website, matched whole.
	//
	// Set it with Value, Values or Null.
	ExactWebsite Filter[string] `json:"exact_website,omitzero"`
	// Professional network URL or shorthand name.
	//
	// Set it with Value, Values or Null.
	ProfessionalNetworkURL Filter[string] `json:"professional_network_url,omitzero"`
	// Headquarters country name. E.g.: 'United States'. Matches words within the name, so 'States' also matches United States; the `exact_` variant matches the whole name.
	//
	// Set it with Value, Values or Null.
	HQCountry Filter[string] `json:"hq_country,omitzero"`
	// Headquarters country name, matched whole and case insensitive. E.g.: 'United States'.
	//
	// Set it with Value, Values or Null.
	ExactHQCountry Filter[string] `json:"exact_hq_country,omitzero"`
	// Two-letter ISO 3166-1 alpha-2 country code of the headquarters. E.g.: 'US', ['US', 'GB'].
	//
	// Set it with Value, Values or Null.
	HQCountryISO2 Filter[string] `json:"hq_country_iso2,omitzero"`
	// Headquarters city.
	//
	// Set it with Value, Values or Null.
	HQCity Filter[string] `json:"hq_city,omitzero"`
	// Headquarters state or region.
	//
	// Set it with Value, Values or Null.
	HQState Filter[string] `json:"hq_state,omitzero"`
	// Headquarters location as a single string.
	//
	// Set it with Value, Values or Null.
	HQLocation Filter[string] `json:"hq_location,omitzero"`
	// Industry. E.g.: 'Software', 'Software | Internet'.
	//
	// Set it with Value, Values or Null.
	Industry Filter[string] `json:"industry,omitzero"`
	// Industry, matched whole and case sensitive.
	//
	// Set it with Value, Values or Null.
	ExactIndustry Filter[string] `json:"exact_industry,omitzero"`
	// Employee size range as stored on the record. E.g.: '51-200'.
	//
	// Set it with Value, Values or Null.
	SizeRange Filter[string] `json:"size_range,omitzero"`
	// Minimum employee count.
	//
	// Set it with Value[int64] or Null.
	EmployeesCountGte Filter[int64] `json:"employees_count_gte,omitzero"`
	// Maximum employee count.
	//
	// Set it with Value[int64] or Null.
	EmployeesCountLte Filter[int64] `json:"employees_count_lte,omitzero"`
	// Earliest founding year. Four digits.
	//
	// Set it with Value[int64] or Null.
	FoundedYearGte Filter[int64] `json:"founded_year_gte,omitzero"`
	// Latest founding year. Four digits.
	//
	// Set it with Value[int64] or Null.
	FoundedYearLte Filter[int64] `json:"founded_year_lte,omitzero"`
	// Company type. E.g.: 'Privately Held'.
	//
	// Set it with Value, Values or Null.
	Type Filter[string] `json:"type,omitzero"`
	// Whether the company sells to businesses.
	//
	// Set it with Value or Null.
	IsB2B Filter[bool] `json:"is_b2b,omitzero"`
	// Whether the company is publicly traded.
	//
	// Set it with Value or Null.
	IsPublic Filter[bool] `json:"is_public,omitzero"`
	// Whether the company sells software as a service.
	//
	// Set it with Value or Null.
	IsSaas Filter[bool] `json:"is_saas,omitzero"`
	// Business model.
	//
	// Set it with Value, Values or Null.
	BusinessModel Filter[string] `json:"business_model,omitzero"`
	// Company description. Searches the description and its enriched variant.
	//
	// Set it with Value, Values or Null.
	Description Filter[string] `json:"description,omitzero"`
	// Categories and keywords.
	//
	// Set it with Value, Values or Null.
	CategoriesAndKeywords Filter[string] `json:"categories_and_keywords,omitzero"`
	// Business areas.
	//
	// Set it with Value, Values or Null.
	BusinessAreas Filter[string] `json:"business_areas,omitzero"`
	// Offerings.
	//
	// Set it with Value, Values or Null.
	Offerings Filter[string] `json:"offerings,omitzero"`
	// Technology used by the company. E.g.: 'Salesforce'. Matched as text, so a value contained in a longer technology name also matches.
	//
	// Set it with Value, Values or Null.
	TechnologiesUsed Filter[string] `json:"technologies_used,omitzero"`
	// Minimum number of active job postings.
	//
	// Set it with Value[int64] or Null.
	ActiveJobPostingsCountGte Filter[int64] `json:"active_job_postings_count_gte,omitzero"`
	// Maximum number of active job postings.
	//
	// Set it with Value[int64] or Null.
	ActiveJobPostingsCountLte Filter[int64] `json:"active_job_postings_count_lte,omitzero"`
	// Title of an active job posting.
	//
	// Set it with Value, Values or Null.
	ActiveJobPostingsTitle Filter[string] `json:"active_job_postings_title,omitzero"`
	// Minimum annual revenue. Matches if either revenue source is in range.
	//
	// Set it with Value[float64] or Null.
	RevenueGte Filter[float64] `json:"revenue_gte,omitzero"`
	// Maximum annual revenue. Matches if either revenue source is in range.
	//
	// Set it with Value[float64] or Null.
	RevenueLte Filter[float64] `json:"revenue_lte,omitzero"`
	// Type of the last funding round. E.g.: 'Series A'. Matched as text, so a value contained in a longer type also matches: 'Seed' returns Pre-Seed rounds too.
	//
	// Set it with Value, Values or Null.
	LastFundingRoundType Filter[string] `json:"last_funding_round_type,omitzero"`
	// Earliest announcement date of the last funding round.
	//
	// Set it with Value or Null.
	LastFundingRoundDateGte Filter[string] `json:"last_funding_round_date_gte,omitzero"`
	// Latest announcement date of the last funding round.
	//
	// Set it with Value or Null.
	LastFundingRoundDateLte Filter[string] `json:"last_funding_round_date_lte,omitzero"`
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
	LastUpdatedAtGte Filter[string] `json:"last_updated_at_gte,omitzero"`
	// Latest record update date.
	//
	// Set it with Value or Null.
	LastUpdatedAtLte Filter[string] `json:"last_updated_at_lte,omitzero"`
	// External source identifier. Matched as text, so a value contained in a longer id also matches.
	//
	// Set it with Value, Values or Null.
	SourceID Filter[string] `json:"source_id,omitzero"`
	// 1 returns only deleted companies, 0 only companies that are not deleted. Leave it out to get both.
	//
	// Set it with Value[int64] or Null.
	IsDeleted Filter[int64] `json:"is_deleted,omitzero"`
	// Company name. Searches the name, its aliases and the legal name.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeName Filter[string] `json:"exclude_name,omitzero"`
	// Company name, matched whole and case sensitive.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeExactName Filter[string] `json:"exclude_exact_name,omitzero"`
	// Company website. Searches the URL, its domain and known aliases.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeWebsite Filter[string] `json:"exclude_website,omitzero"`
	// Headquarters country name. E.g.: 'United States'. Matches words within the name, so 'States' also matches United States; the `exact_` variant matches the whole name.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeHQCountry Filter[string] `json:"exclude_hq_country,omitzero"`
	// Headquarters country name, matched whole and case insensitive. E.g.: 'United States'.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeExactHQCountry Filter[string] `json:"exclude_exact_hq_country,omitzero"`
	// Two-letter ISO 3166-1 alpha-2 country code of the headquarters. E.g.: 'US', ['US', 'GB'].
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeHQCountryISO2 Filter[string] `json:"exclude_hq_country_iso2,omitzero"`
	// Industry. E.g.: 'Software', 'Software | Internet'.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeIndustry Filter[string] `json:"exclude_industry,omitzero"`
	// Industry, matched whole and case sensitive.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeExactIndustry Filter[string] `json:"exclude_exact_industry,omitzero"`
	// Company type. E.g.: 'Privately Held'.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeType Filter[string] `json:"exclude_type,omitzero"`
	// Company description. Searches the description and its enriched variant.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeDescription Filter[string] `json:"exclude_description,omitzero"`
	// Categories and keywords.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeCategoriesAndKeywords Filter[string] `json:"exclude_categories_and_keywords,omitzero"`
	// Business areas.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeBusinessAreas Filter[string] `json:"exclude_business_areas,omitzero"`
	// Offerings.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeOfferings Filter[string] `json:"exclude_offerings,omitzero"`
	// Technology used by the company. E.g.: 'Salesforce'. Matched as text, so a value contained in a longer technology name also matches.
	//
	// Set it with Value or Values; an exclude_ filter does not accept null.
	ExcludeTechnologiesUsed Filter[string] `json:"exclude_technologies_used,omitzero"`
}

// MultiSourceCompanyPreview is the MultiSourceCompanyPreview schema of the Coresignal API.
type MultiSourceCompanyPreview struct {
	ID             *int64   `json:"id,omitempty"`
	CompanyName    *string  `json:"company_name,omitempty"`
	Website        *string  `json:"website,omitempty"`
	UniqueDomain   *bool    `json:"unique_domain,omitempty"`
	SizeRange      *string  `json:"size_range,omitempty"`
	EmployeesCount *int64   `json:"employees_count,omitempty"`
	Industry       *string  `json:"industry,omitempty"`
	HQCountry      *string  `json:"hq_country,omitempty"`
	CompanyLogo    *string  `json:"company_logo,omitempty"`
	Score          *float64 `json:"_score,omitempty"`
}

// MultiSourceCompanyResponseModel is the MultiSourceCompanyResponseModel schema of the Coresignal API.
type MultiSourceCompanyResponseModel struct {
	ID                                              *int64                                                `json:"id,omitempty"`
	SourceID                                        *string                                               `json:"source_id,omitempty"`
	CompanyName                                     *string                                               `json:"company_name,omitempty"`
	CompanyNameAlias                                []string                                              `json:"company_name_alias,omitempty"`
	CompanyLegalName                                *string                                               `json:"company_legal_name,omitempty"`
	CreatedAt                                       *string                                               `json:"created_at,omitempty"`
	LastUpdatedAt                                   *string                                               `json:"last_updated_at,omitempty"`
	Website                                         *string                                               `json:"website,omitempty"`
	WebsiteDomain                                   *string                                               `json:"website_domain,omitempty"`
	WebsiteAlias                                    []string                                              `json:"website_alias,omitempty"`
	UniqueWebsite                                   *bool                                                 `json:"unique_website,omitempty"`
	UniqueDomain                                    *bool                                                 `json:"unique_domain,omitempty"`
	ExpiredDomain                                   *bool                                                 `json:"expired_domain,omitempty"`
	IsDeleted                                       *int64                                                `json:"is_deleted,omitempty"`
	Quality                                         *int64                                                `json:"quality,omitempty"`
	ProcessedAt                                     *string                                               `json:"processed_at,omitempty"`
	FacebookURL                                     []string                                              `json:"facebook_url,omitempty"`
	TwitterURL                                      []string                                              `json:"twitter_url,omitempty"`
	CrunchbaseURL                                   *string                                               `json:"crunchbase_url,omitempty"`
	InstagramURL                                    []string                                              `json:"instagram_url,omitempty"`
	YoutubeURL                                      []string                                              `json:"youtube_url,omitempty"`
	GithubURL                                       []string                                              `json:"github_url,omitempty"`
	RedditURL                                       []string                                              `json:"reddit_url,omitempty"`
	DiscordURL                                      []string                                              `json:"discord_url,omitempty"`
	PinterestURL                                    []string                                              `json:"pinterest_url,omitempty"`
	TiktokURL                                       []string                                              `json:"tiktok_url,omitempty"`
	CompanyLogo                                     *string                                               `json:"company_logo,omitempty"`
	CompanyLogoURL                                  *string                                               `json:"company_logo_url,omitempty"`
	StockTicker                                     []StockTickerItem                                     `json:"stock_ticker,omitempty"`
	IsB2B                                           *int64                                                `json:"is_b2b,omitempty"`
	BusinessAreas                                   []string                                              `json:"business_areas,omitempty"`
	Offerings                                       []string                                              `json:"offerings,omitempty"`
	IsSaas                                          *bool                                                 `json:"is_saas,omitempty"`
	BusinessModel                                   []string                                              `json:"business_model,omitempty"`
	IsPublic                                        *bool                                                 `json:"is_public,omitempty"`
	Description                                     *string                                               `json:"description,omitempty"`
	DescriptionEnriched                             *string                                               `json:"description_enriched,omitempty"`
	DescriptionMetadataRaw                          *string                                               `json:"description_metadata_raw,omitempty"`
	Tagline                                         *string                                               `json:"tagline,omitempty"`
	SICCodes                                        []string                                              `json:"sic_codes,omitempty"`
	NAICSCodes                                      []string                                              `json:"naics_codes,omitempty"`
	Industry                                        *string                                               `json:"industry,omitempty"`
	CategoriesAndKeywords                           []string                                              `json:"categories_and_keywords,omitempty"`
	Type                                            *string                                               `json:"type,omitempty"`
	Status                                          *Status                                               `json:"status,omitempty"`
	FoundedYear                                     *string                                               `json:"founded_year,omitempty"`
	SizeRange                                       *string                                               `json:"size_range,omitempty"`
	EmployeesCount                                  *int64                                                `json:"employees_count,omitempty"`
	FollowersCountTwitter                           *int64                                                `json:"followers_count_twitter,omitempty"`
	FollowersCountOwler                             *int64                                                `json:"followers_count_owler,omitempty"`
	HQRegion                                        []string                                              `json:"hq_region,omitempty"`
	HQCountry                                       *string                                               `json:"hq_country,omitempty"`
	HQCountryISO2                                   *string                                               `json:"hq_country_iso2,omitempty"`
	HQCountryISO3                                   *string                                               `json:"hq_country_iso3,omitempty"`
	HQLocation                                      *string                                               `json:"hq_location,omitempty"`
	HQFullAddress                                   *string                                               `json:"hq_full_address,omitempty"`
	HQCity                                          *string                                               `json:"hq_city,omitempty"`
	HQState                                         *string                                               `json:"hq_state,omitempty"`
	HQStreet                                        *string                                               `json:"hq_street,omitempty"`
	HQZipcode                                       *string                                               `json:"hq_zipcode,omitempty"`
	HQLatitude                                      *float64                                              `json:"hq_latitude,omitempty"`
	HQLongitude                                     *float64                                              `json:"hq_longitude,omitempty"`
	HQApartment                                     *string                                               `json:"hq_apartment,omitempty"`
	HQSuite                                         *string                                               `json:"hq_suite,omitempty"`
	CompanyLocationsFull                            []CompanyLocationsFullItem                            `json:"company_locations_full,omitempty"`
	CompanyUpdates                                  []CompanyUpdatesItem                                  `json:"company_updates,omitempty"`
	NumTechnologiesUsed                             *int64                                                `json:"num_technologies_used,omitempty"`
	TechnologiesUsed                                []TechnologyItem                                      `json:"technologies_used,omitempty"`
	IPODate                                         *string                                               `json:"ipo_date,omitempty"`
	IPOSharePrice                                   *int64                                                `json:"ipo_share_price,omitempty"`
	IPOSharePriceCurrency                           *string                                               `json:"ipo_share_price_currency,omitempty"`
	StockInformation                                []StockInformationItem                                `json:"stock_information,omitempty"`
	RevenueAnnualRange                              *RevenueAnnualRange                                   `json:"revenue_annual_range,omitempty"`
	RevenueAnnual                                   *RevenueAnnual                                        `json:"revenue_annual,omitempty"`
	RevenueQuarterly                                *RevenueQuarterly                                     `json:"revenue_quarterly,omitempty"`
	IncomeStatements                                []IncomeStatementsItem                                `json:"income_statements,omitempty"`
	LastFundingRound                                *LastFundingRound                                     `json:"last_funding_round,omitempty"`
	FundingRounds                                   []FundingRoundsItem                                   `json:"funding_rounds,omitempty"`
	OwnershipStatus                                 *string                                               `json:"ownership_status,omitempty"`
	ParentCompanyInformation                        *ParentCompanyInformation                             `json:"parent_company_information,omitempty"`
	AcquiredBySummary                               *AcquiredBySummary                                    `json:"acquired_by_summary,omitempty"`
	NumAcquisitionsSource1                          *int64                                                `json:"num_acquisitions_source_1,omitempty"`
	AcquisitionListSource1                          []AcquisitionListSource1Item                          `json:"acquisition_list_source_1,omitempty"`
	NumAcquisitionsSource2                          *int64                                                `json:"num_acquisitions_source_2,omitempty"`
	AcquisitionListSource2                          []AcquisitionListSource2Item                          `json:"acquisition_list_source_2,omitempty"`
	NumAcquisitionsSource5                          *int64                                                `json:"num_acquisitions_source_5,omitempty"`
	AcquisitionListSource5                          []AcquisitionListSource5Item                          `json:"acquisition_list_source_5,omitempty"`
	Competitors                                     []CompetitorsItem                                     `json:"competitors,omitempty"`
	CompetitorsWebsites                             []CompetitorsWebsitesItem                             `json:"competitors_websites,omitempty"`
	AffiliatedPages                                 []AffiliatedPagesItem                                 `json:"affiliated_pages,omitempty"`
	SimilarPages                                    []SimilarPagesItem                                    `json:"similar_pages,omitempty"`
	CompanyPhoneNumbers                             []string                                              `json:"company_phone_numbers,omitempty"`
	CompanyEmails                                   []string                                              `json:"company_emails,omitempty"`
	PricingAvailable                                *bool                                                 `json:"pricing_available,omitempty"`
	FreeTrialAvailable                              *bool                                                 `json:"free_trial_available,omitempty"`
	DemoAvailable                                   *bool                                                 `json:"demo_available,omitempty"`
	IsDownloadable                                  *bool                                                 `json:"is_downloadable,omitempty"`
	MobileAppsExist                                 *bool                                                 `json:"mobile_apps_exist,omitempty"`
	OnlineReviewsExist                              *bool                                                 `json:"online_reviews_exist,omitempty"`
	DocumentationExist                              *bool                                                 `json:"documentation_exist,omitempty"`
	ProductReviewsCount                             *int64                                                `json:"product_reviews_count,omitempty"`
	ProductReviewsAggregateScore                    *float64                                              `json:"product_reviews_aggregate_score,omitempty"`
	ProductReviewsScoreDistribution                 *ProductReviewsScoreDistribution                      `json:"product_reviews_score_distribution,omitempty"`
	ProductPricingSummary                           []ProductPricingSummaryItem                           `json:"product_pricing_summary,omitempty"`
	NumNewsArticles                                 *int64                                                `json:"num_news_articles,omitempty"`
	NewsArticles                                    []NewsArticlesItem                                    `json:"news_articles,omitempty"`
	TotalWebsiteVisitsMonthly                       *int64                                                `json:"total_website_visits_monthly,omitempty"`
	VisitsChangeMonthly                             *float64                                              `json:"visits_change_monthly,omitempty"`
	RankGlobal                                      *int64                                                `json:"rank_global,omitempty"`
	RankCountry                                     *int64                                                `json:"rank_country,omitempty"`
	RankCategory                                    *int64                                                `json:"rank_category,omitempty"`
	VisitsBreakdownByCountry                        []VisitsBreakdownByCountryItem                        `json:"visits_breakdown_by_country,omitempty"`
	VisitsBreakdownByGender                         *VisitsBreakdownByGender                              `json:"visits_breakdown_by_gender,omitempty"`
	VisitsBreakdownByAge                            *VisitsBreakdownByAge                                 `json:"visits_breakdown_by_age,omitempty"`
	BounceRate                                      *float64                                              `json:"bounce_rate,omitempty"`
	PagesPerVisit                                   *float64                                              `json:"pages_per_visit,omitempty"`
	AverageVisitDurationSeconds                     *float64                                              `json:"average_visit_duration_seconds,omitempty"`
	SimilarlyRankedWebsites                         []string                                              `json:"similarly_ranked_websites,omitempty"`
	TopTopics                                       []string                                              `json:"top_topics,omitempty"`
	CompanyEmployeeReviewsCount                     *int64                                                `json:"company_employee_reviews_count,omitempty"`
	CompanyEmployeeReviewsAggregateScore            *float64                                              `json:"company_employee_reviews_aggregate_score,omitempty"`
	EmployeeReviewsScoreBreakdown                   *EmployeeReviewsScoreBreakdown                        `json:"employee_reviews_score_breakdown,omitempty"`
	EmployeeReviewsScoreDistribution                *EmployeeReviewsScoreDistribution                     `json:"employee_reviews_score_distribution,omitempty"`
	ActiveJobPostingsCount                          *int64                                                `json:"active_job_postings_count,omitempty"`
	ActiveJobPostings                               []ActiveJobPostingsItem                               `json:"active_job_postings,omitempty"`
	ActiveJobPostingsCountChange                    *ActiveJobPostingsCountChange                         `json:"active_job_postings_count_change,omitempty"`
	ActiveJobPostingsCountByMonth                   []ActiveJobPostingsCountByMonthItem                   `json:"active_job_postings_count_by_month,omitempty"`
	BaseSalary                                      []BaseSalaryItem                                      `json:"base_salary,omitempty"`
	AdditionalPay                                   []AdditionalPayItem                                   `json:"additional_pay,omitempty"`
	TotalSalary                                     []TotalSalaryItem                                     `json:"total_salary,omitempty"`
	EmployeesCountInferred                          *int64                                                `json:"employees_count_inferred,omitempty"`
	EmployeesCountInferredByMonth                   []EmployeesCountInferredByMonthItem                   `json:"employees_count_inferred_by_month,omitempty"`
	DeparturesCount                                 *int64                                                `json:"departures_count,omitempty"`
	DeparturesCountByMonth                          []DeparturesCountByMonthItem                          `json:"departures_count_by_month,omitempty"`
	EmployeeAttritionRate                           *float64                                              `json:"employee_attrition_rate,omitempty"`
	EmployeeAttritionRateByMonth                    []EmployeeAttritionRateByMonthItem                    `json:"employee_attrition_rate_by_month,omitempty"`
	TopPreviousCompanies                            []TopPreviousCompaniesItem                            `json:"top_previous_companies,omitempty"`
	TopNextCompanies                                []TopNextCompaniesItem                                `json:"top_next_companies,omitempty"`
	KeyExecutives                                   []KeyExecutivesItem                                   `json:"key_executives,omitempty"`
	FeaturedEmployees                               []FeaturedEmployeesItem                               `json:"featured_employees,omitempty"`
	KeyEmployeeChangeEvents                         []KeyEmployeeChangeEventsItem                         `json:"key_employee_change_events,omitempty"`
	KeyExecutiveArrivals                            []KeyExecutiveArrivalsItem                            `json:"key_executive_arrivals,omitempty"`
	KeyExecutiveDepartures                          []KeyExecutiveDeparturesItem                          `json:"key_executive_departures,omitempty"`
	EmployeesCountChange                            *EmployeesCountChange                                 `json:"employees_count_change,omitempty"`
	EmployeesCountByMonth                           []EmployeesCountByMonthItem                           `json:"employees_count_by_month,omitempty"`
	EmployeesCountBreakdownBySeniority              *EmployeesCountBreakdownBySeniority                   `json:"employees_count_breakdown_by_seniority,omitempty"`
	EmployeesCountBreakdownBySeniorityByMonth       []EmployeesCountBreakdownBySeniorityByMonthItem       `json:"employees_count_breakdown_by_seniority_by_month,omitempty"`
	EmployeesCountBreakdownByDepartment             *EmployeesCountBreakdownByDepartment                  `json:"employees_count_breakdown_by_department,omitempty"`
	EmployeesCountBreakdownByDepartmentByMonth      []EmployeesCountBreakdownByDepartmentByMonthItem      `json:"employees_count_breakdown_by_department_by_month,omitempty"`
	AvgTenureBySeniorityMonths                      *AvgTenureBySeniorityMonths                           `json:"avg_tenure_by_seniority_months,omitempty"`
	AvgTenureByDepartmentMonths                     *AvgTenureByDepartmentMonths                          `json:"avg_tenure_by_department_months,omitempty"`
	EmployeesCountBreakdownByRegion                 *EmployeesCountBreakdownByRegion                      `json:"employees_count_breakdown_by_region,omitempty"`
	EmployeesCountBreakdownByRegionByMonth          []EmployeesCountBreakdownByRegionByMonthItem          `json:"employees_count_breakdown_by_region_by_month,omitempty"`
	EmployeesCountByCountry                         []EmployeesCountByCountry                             `json:"employees_count_by_country,omitempty"`
	EmployeesCountByCountryByMonth                  []EmployeesCountByCountryByMonthItem                  `json:"employees_count_by_country_by_month,omitempty"`
	ProductReviewsScoreChange                       *ProductReviewsScoreChange                            `json:"product_reviews_score_change,omitempty"`
	ProductReviewsScoreByMonth                      []ProductReviewsScoreByMonthItem                      `json:"product_reviews_score_by_month,omitempty"`
	TotalWebsiteVisitsChange                        *TotalWebsiteVisitsChange                             `json:"total_website_visits_change,omitempty"`
	TotalWebsiteVisitsByMonth                       []TotalWebsiteVisitsByMonthItem                       `json:"total_website_visits_by_month,omitempty"`
	EmployeeReviewsScoreAggregatedChange            *EmployeeReviewsScoreAggregatedChange                 `json:"employee_reviews_score_aggregated_change,omitempty"`
	EmployeeReviewsScoreAggregatedByMonth           []EmployeeReviewsScoreAggregatedByMonthItem           `json:"employee_reviews_score_aggregated_by_month,omitempty"`
	EmployeeReviewsScoreBusinessOutlookChange       *EmployeeReviewsScoreBusinessOutlookChange            `json:"employee_reviews_score_business_outlook_change,omitempty"`
	EmployeeReviewsScoreBusinessOutlookByMonth      []EmployeeReviewsScoreBusinessOutlookByMonthItem      `json:"employee_reviews_score_business_outlook_by_month,omitempty"`
	EmployeeReviewsScoreCareerOpportunitiesChange   *EmployeeReviewsScoreCareerOpportunitiesChange        `json:"employee_reviews_score_career_opportunities_change,omitempty"`
	EmployeeReviewsScoreCareerOpportunitiesByMonth  []EmployeeReviewsScoreCareerOpportunitiesByMonthItem  `json:"employee_reviews_score_career_opportunities_by_month,omitempty"`
	EmployeeReviewsScoreCEOApprovalChange           *EmployeeReviewsScoreCEOApprovalChange                `json:"employee_reviews_score_ceo_approval_change,omitempty"`
	EmployeeReviewsScoreCEOApprovalByMonth          []EmployeeReviewsScoreCEOApprovalByMonthItem          `json:"employee_reviews_score_ceo_approval_by_month,omitempty"`
	EmployeeReviewsScoreCompensationBenefitsChange  *EmployeeReviewsScoreCompensationBenefitsChange       `json:"employee_reviews_score_compensation_benefits_change,omitempty"`
	EmployeeReviewsScoreCompensationBenefitsByMonth []EmployeeReviewsScoreCompensationBenefitsByMonthItem `json:"employee_reviews_score_compensation_benefits_by_month,omitempty"`
	EmployeeReviewsScoreCultureValuesChange         *EmployeeReviewsScoreCultureValuesChange              `json:"employee_reviews_score_culture_values_change,omitempty"`
	EmployeeReviewsScoreCultureValuesByMonth        []EmployeeReviewsScoreCultureValuesByMonthItem        `json:"employee_reviews_score_culture_values_by_month,omitempty"`
	EmployeeReviewsScoreDiversityInclusionChange    *EmployeeReviewsScoreDiversityInclusionChange         `json:"employee_reviews_score_diversity_inclusion_change,omitempty"`
	EmployeeReviewsScoreDiversityInclusionByMonth   []EmployeeReviewsScoreDiversityInclusionByMonthItem   `json:"employee_reviews_score_diversity_inclusion_by_month,omitempty"`
	EmployeeReviewsScoreRecommendChange             *EmployeeReviewsScoreRecommendChange                  `json:"employee_reviews_score_recommend_change,omitempty"`
	EmployeeReviewsScoreRecommendByMonth            []EmployeeReviewsScoreRecommendByMonthItem            `json:"employee_reviews_score_recommend_by_month,omitempty"`
	EmployeeReviewsScoreSeniorManagementChange      *EmployeeReviewsScoreSeniorManagementChange           `json:"employee_reviews_score_senior_management_change,omitempty"`
	EmployeeReviewsScoreSeniorManagementByMonth     []EmployeeReviewsScoreSeniorManagementByMonthItem     `json:"employee_reviews_score_senior_management_by_month,omitempty"`
	EmployeeReviewsScoreWorkLifeBalanceChange       *EmployeeReviewsScoreWorkLifeBalanceChange            `json:"employee_reviews_score_work_life_balance_change,omitempty"`
	EmployeeReviewsScoreWorkLifeBalanceByMonth      []EmployeeReviewsScoreWorkLifeBalanceByMonthItem      `json:"employee_reviews_score_work_life_balance_by_month,omitempty"`
}

// NewsArticlesItem is the NewsArticlesItem schema of the Coresignal API.
type NewsArticlesItem struct {
	Headline      *string `json:"headline,omitempty"`
	PublishedDate *string `json:"published_date,omitempty"`
	Summary       *string `json:"summary,omitempty"`
	ArticleURL    *string `json:"article_url,omitempty"`
	Source        *string `json:"source,omitempty"`
}

// ParentCompanyInformation is the ParentCompanyInformation schema of the Coresignal API.
type ParentCompanyInformation struct {
	ParentCompanyID      *int64  `json:"parent_company_id,omitempty"`
	ParentCompanyName    *string `json:"parent_company_name,omitempty"`
	ParentCompanyWebsite *string `json:"parent_company_website,omitempty"`
	Date                 *string `json:"date,omitempty"`
}

// PartnerIdentifiersItem is the PartnerIdentifiersItem schema of the Coresignal API.
type PartnerIdentifiersItem struct {
	Name     *string `json:"name,omitempty"`
	EntityID *int64  `json:"entity_id,omitempty"`
	Entity   *string `json:"entity,omitempty"`
}

// ProductPricingSummaryItem is the ProductPricingSummaryItem schema of the Coresignal API.
type ProductPricingSummaryItem struct {
	Details *string `json:"details,omitempty"`
	Price   *string `json:"price,omitempty"`
	Type    *string `json:"type,omitempty"`
}

// ProductReviewsScoreByMonthItem is the ProductReviewsScoreByMonthItem schema of the Coresignal API.
type ProductReviewsScoreByMonthItem struct {
	ProductReviewsScore *float64 `json:"product_reviews_score,omitempty"`
	Date                *string  `json:"date,omitempty"`
}

// ProductReviewsScoreChange is the ProductReviewsScoreChange schema of the Coresignal API.
type ProductReviewsScoreChange struct {
	Current         *float64 `json:"current,omitempty"`
	ChangeMonthly   *float64 `json:"change_monthly,omitempty"`
	ChangeQuarterly *float64 `json:"change_quarterly,omitempty"`
	ChangeYearly    *float64 `json:"change_yearly,omitempty"`
}

// ProductReviewsScoreDistribution is the ProductReviewsScoreDistribution schema of the Coresignal API.
type ProductReviewsScoreDistribution struct {
	Score1 *int64 `json:"score_1,omitempty"`
	Score2 *int64 `json:"score_2,omitempty"`
	Score3 *int64 `json:"score_3,omitempty"`
	Score4 *int64 `json:"score_4,omitempty"`
	Score5 *int64 `json:"score_5,omitempty"`
}

// RevenueAnnual is the RevenueAnnual schema of the Coresignal API.
type RevenueAnnual struct {
	Source5AnnualRevenue *Source5AnnualRevenue `json:"source_5_annual_revenue,omitempty"`
	Source1AnnualRevenue *Source1AnnualRevenue `json:"source_1_annual_revenue,omitempty"`
}

// RevenueAnnualRange is the RevenueAnnualRange schema of the Coresignal API.
type RevenueAnnualRange struct {
	Source4AnnualRevenueRange *Source4AnnualRevenueRange `json:"source_4_annual_revenue_range,omitempty"`
	Source6AnnualRevenueRange *Source6AnnualRevenueRange `json:"source_6_annual_revenue_range,omitempty"`
}

// RevenueQuarterly is the RevenueQuarterly schema of the Coresignal API.
type RevenueQuarterly struct {
	Value    *float64 `json:"value,omitempty"`
	Currency *string  `json:"currency,omitempty"`
}

// SimilarPagesItem is the SimilarPagesItem schema of the Coresignal API.
type SimilarPagesItem struct {
	ID       *string `json:"id,omitempty"`
	Name     *string `json:"name,omitempty"`
	Industry *string `json:"industry,omitempty"`
	URL      *string `json:"url,omitempty"`
	Location *string `json:"location,omitempty"`
}

// Source1AnnualRevenue is the Source1AnnualRevenue schema of the Coresignal API.
type Source1AnnualRevenue struct {
	AnnualRevenue         *float64 `json:"annual_revenue,omitempty"`
	AnnualRevenueCurrency *string  `json:"annual_revenue_currency,omitempty"`
}

// Source4AnnualRevenueRange is the Source4AnnualRevenueRange schema of the Coresignal API.
type Source4AnnualRevenueRange struct {
	AnnualRevenueRangeFrom     *float64 `json:"annual_revenue_range_from,omitempty"`
	AnnualRevenueRangeTo       *float64 `json:"annual_revenue_range_to,omitempty"`
	AnnualRevenueRangeCurrency *string  `json:"annual_revenue_range_currency,omitempty"`
}

// Source5AnnualRevenue is the Source5AnnualRevenue schema of the Coresignal API.
type Source5AnnualRevenue struct {
	AnnualRevenue         *int64  `json:"annual_revenue,omitempty"`
	AnnualRevenueCurrency *string `json:"annual_revenue_currency,omitempty"`
}

// Source6AnnualRevenueRange is the Source6AnnualRevenueRange schema of the Coresignal API.
type Source6AnnualRevenueRange struct {
	AnnualRevenueRangeFrom     *float64 `json:"annual_revenue_range_from,omitempty"`
	AnnualRevenueRangeTo       *float64 `json:"annual_revenue_range_to,omitempty"`
	AnnualRevenueRangeCurrency *string  `json:"annual_revenue_range_currency,omitempty"`
}

// Status is the Status schema of the Coresignal API.
type Status struct {
	Value   *string `json:"value,omitempty"`
	Comment *string `json:"comment,omitempty"`
}

// StockInformationItem is the StockInformationItem schema of the Coresignal API.
type StockInformationItem struct {
	ClosingPrice *float64 `json:"closing_price,omitempty"`
	Currency     *string  `json:"currency,omitempty"`
	Date         *string  `json:"date,omitempty"`
	Marketcap    *float64 `json:"marketcap,omitempty"`
}

// StockTickerItem is the StockTickerItem schema of the Coresignal API.
type StockTickerItem struct {
	Exchange *string `json:"exchange,omitempty"`
	Ticker   *string `json:"ticker,omitempty"`
}

// TechnologyItem is the TechnologyItem schema of the Coresignal API.
type TechnologyItem struct {
	Technology      *string `json:"technology,omitempty"`
	FirstVerifiedAt *string `json:"first_verified_at,omitempty"`
	LastVerifiedAt  *string `json:"last_verified_at,omitempty"`
}

// TopNextCompaniesItem is the TopNextCompaniesItem schema of the Coresignal API.
type TopNextCompaniesItem struct {
	CompanyID   *int64  `json:"company_id,omitempty"`
	CompanyName *string `json:"company_name,omitempty"`
	Count       *int64  `json:"count,omitempty"`
}

// TopPreviousCompaniesItem is the TopPreviousCompaniesItem schema of the Coresignal API.
type TopPreviousCompaniesItem struct {
	CompanyID   *int64  `json:"company_id,omitempty"`
	CompanyName *string `json:"company_name,omitempty"`
	Count       *int64  `json:"count,omitempty"`
}

// TotalSalaryItem is the TotalSalaryItem schema of the Coresignal API.
type TotalSalaryItem struct {
	Title           *string  `json:"title,omitempty"`
	SalaryP25       *float64 `json:"salary_p25,omitempty"`
	SalaryMedian    *float64 `json:"salary_median,omitempty"`
	SalaryP75       *float64 `json:"salary_p75,omitempty"`
	Currency        *string  `json:"currency,omitempty"`
	PayPeriod       *string  `json:"pay_period,omitempty"`
	SalaryUpdatedAt *string  `json:"salary_updated_at,omitempty"`
}

// TotalWebsiteVisitsByMonthItem is the TotalWebsiteVisitsByMonthItem schema of the Coresignal API.
type TotalWebsiteVisitsByMonthItem struct {
	TotalWebsiteVisits *int64  `json:"total_website_visits,omitempty"`
	Date               *string `json:"date,omitempty"`
}

// TotalWebsiteVisitsChange is the TotalWebsiteVisitsChange schema of the Coresignal API.
type TotalWebsiteVisitsChange struct {
	Current                   *int64   `json:"current,omitempty"`
	ChangeMonthly             *int64   `json:"change_monthly,omitempty"`
	ChangeMonthlyPercentage   *float64 `json:"change_monthly_percentage,omitempty"`
	ChangeQuarterly           *int64   `json:"change_quarterly,omitempty"`
	ChangeQuarterlyPercentage *float64 `json:"change_quarterly_percentage,omitempty"`
	ChangeYearly              *int64   `json:"change_yearly,omitempty"`
	ChangeYearlyPercentage    *float64 `json:"change_yearly_percentage,omitempty"`
}

// VisitsBreakdownByAge is the VisitsBreakdownByAge schema of the Coresignal API.
type VisitsBreakdownByAge struct {
	Age18_24Percentage  *float64 `json:"age_18_24_percentage,omitempty"`
	Age25_34Percentage  *float64 `json:"age_25_34_percentage,omitempty"`
	Age35_44Percentage  *float64 `json:"age_35_44_percentage,omitempty"`
	Age45_54Percentage  *float64 `json:"age_45_54_percentage,omitempty"`
	Age55_64Percentage  *float64 `json:"age_55_64_percentage,omitempty"`
	Age65PlusPercentage *float64 `json:"age_65_plus_percentage,omitempty"`
}

// VisitsBreakdownByCountryItem is the VisitsBreakdownByCountryItem schema of the Coresignal API.
type VisitsBreakdownByCountryItem struct {
	Country                 *string  `json:"country,omitempty"`
	Percentage              *float64 `json:"percentage,omitempty"`
	PercentageMonthlyChange *float64 `json:"percentage_monthly_change,omitempty"`
}

// VisitsBreakdownByGender is the VisitsBreakdownByGender schema of the Coresignal API.
type VisitsBreakdownByGender struct {
	MalePercentage   *float64 `json:"male_percentage,omitempty"`
	FemalePercentage *float64 `json:"female_percentage,omitempty"`
}

// MultiSourceCompanyBundle is the MultiSourceCompanyBundle schema of the Coresignal API. Its values are the constants below.
type MultiSourceCompanyBundle string

// The values of MultiSourceCompanyBundle.
const (
	MultiSourceCompanyBundleCompanyIntelligence   MultiSourceCompanyBundle = "company_intelligence"
	MultiSourceCompanyBundleCoreCompanyData       MultiSourceCompanyBundle = "core_company_data"
	MultiSourceCompanyBundleFinancialInformation  MultiSourceCompanyBundle = "financial_information"
	MultiSourceCompanyBundleGrowthSignals         MultiSourceCompanyBundle = "growth_signals"
	MultiSourceCompanyBundleWorkforceIntelligence MultiSourceCompanyBundle = "workforce_intelligence"
)
