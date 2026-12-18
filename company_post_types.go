// Code generated from the public Coresignal API specification. DO NOT EDIT.

package coresignal

// PostCompanyCommentItem is the CommentItem schema of the Coresignal API, as the PostCompany schemas use it.
type PostCompanyCommentItem struct {
	FullName      *string `json:"full_name,omitempty"`
	Headline      *string `json:"headline,omitempty"`
	ProfileURL    *string `json:"profile_url,omitempty"`
	Body          *string `json:"body,omitempty"`
	ReactionCount *int64  `json:"reaction_count,omitempty"`
	DatePublished *string `json:"date_published,omitempty"`
	CreatedAt     *string `json:"created_at,omitempty"`
	UpdatedAt     *string `json:"updated_at,omitempty"`
	Deleted       *int64  `json:"deleted,omitempty"`
}

// PostCompanyMentionItem is the MentionItem schema of the Coresignal API, as the PostCompany schemas use it.
type PostCompanyMentionItem struct {
	FullName *string `json:"full_name,omitempty"`
	URL      *string `json:"url,omitempty"`
}

// PostCompanyFilters is the PostCompanyFilters schema of the Coresignal API. Set the fields to send; a field left unset is not sent.
type PostCompanyFilters struct {
	// Professional network URL of the company that authored the post. Takes the full URL; a shorthand name does not match.
	//
	// Set it with Value; this filter does not accept null.
	CompanyURL Filter[string] `json:"company_url,omitzero"`
	// Text in the body of the company post. E.g.: 'hiring'; '(product launch) OR announcement'
	//
	// Set it with Value; this filter does not accept null.
	ArticleBody Filter[string] `json:"article_body,omitzero"`
	// Professional network profile URL of a commenter on the post. Takes the full URL; a shorthand name does not match.
	//
	// Set it with Value; this filter does not accept null.
	CommentsProfileURL Filter[string] `json:"comments_profile_url,omitzero"`
	// Text in the body of a comment on the post. E.g.: 'congratulations'; '(great news) OR welcome'
	//
	// Set it with Value; this filter does not accept null.
	CommentsBody Filter[string] `json:"comments_body,omitzero"`
	// Date when the post was published. Greater (or equal) than {value}. Format: YYYY-MM-DD. E.g.: 2021-02-26
	//
	// Set it with Value; this filter does not accept null.
	DatePublishedGte Filter[string] `json:"date_published_gte,omitzero"`
	// Date when the post was published. Less (or equal) than {value}. Format: YYYY-MM-DD. E.g.: 2021-02-26
	//
	// Set it with Value; this filter does not accept null.
	DatePublishedLte Filter[string] `json:"date_published_lte,omitzero"`
}

// PostCompanyResponseModel is the PostCompanyResponseModel schema of the Coresignal API.
type PostCompanyResponseModel struct {
	ID                *int64                       `json:"id,omitempty"`
	URL               *string                      `json:"url,omitempty"`
	CompanyID         *int64                       `json:"company_id,omitempty"`
	CompanySourceID   *int64                       `json:"company_source_id,omitempty"`
	CompanyName       *string                      `json:"company_name,omitempty"`
	CompanyURL        *string                      `json:"company_url,omitempty"`
	CompanyHeadline   *string                      `json:"company_headline,omitempty"`
	CompanyLogoURL    *string                      `json:"company_logo_url,omitempty"`
	CompanyPostsCount *int64                       `json:"company_posts_count,omitempty"`
	FollowerCount     *int64                       `json:"follower_count,omitempty"`
	DatePublished     *string                      `json:"date_published,omitempty"`
	CreatedAt         *string                      `json:"created_at,omitempty"`
	Deleted           *int64                       `json:"deleted,omitempty"`
	UpdatedAt         *string                      `json:"updated_at,omitempty"`
	ProcessedAt       *string                      `json:"processed_at,omitempty"`
	ReceivedAt        *string                      `json:"received_at,omitempty"`
	ArticleBody       *string                      `json:"article_body,omitempty"`
	ImageURL          *string                      `json:"image_url,omitempty"`
	Hashtags          []string                     `json:"hashtags,omitempty"`
	Mentions          []PostCompanyMentionItem     `json:"mentions,omitempty"`
	ReactionCount     *int64                       `json:"reaction_count,omitempty"`
	CommentCount      *int64                       `json:"comment_count,omitempty"`
	Comments          []PostCompanyCommentItem     `json:"comments,omitempty"`
	ResharedPost      *PostCompanyResharedPostItem `json:"reshared_post,omitempty"`
}

// PostCompanyResharedPostItem is the ResharedPostItem schema of the Coresignal API, as the PostCompany schemas use it.
type PostCompanyResharedPostItem struct {
	ID               *string  `json:"id,omitempty"`
	URL              *string  `json:"url,omitempty"`
	AuthorName       *string  `json:"author_name,omitempty"`
	AuthorProfileURL *string  `json:"author_profile_url,omitempty"`
	ArticleBody      *string  `json:"article_body,omitempty"`
	ImageURL         []string `json:"image_url,omitempty"`
	Hashtags         []string `json:"hashtags,omitempty"`
	DatePublished    *string  `json:"date_published,omitempty"`
	CompanyID        *int64   `json:"company_id,omitempty"`
}
