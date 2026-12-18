// Code generated from the public Coresignal API specification. DO NOT EDIT.

package coresignal

// PostEmployeeCommentItem is the CommentItem schema of the Coresignal API, as the PostEmployee schemas use it.
type PostEmployeeCommentItem struct {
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

// PostEmployeeMentionItem is the MentionItem schema of the Coresignal API, as the PostEmployee schemas use it.
type PostEmployeeMentionItem struct {
	FullName *string `json:"full_name,omitempty"`
	URL      *string `json:"url,omitempty"`
}

// PostEmployeeFilters is the PostEmployeeFilters schema of the Coresignal API. Set the fields to send; a field left unset is not sent.
type PostEmployeeFilters struct {
	// Professional network profile URL of the employee who authored the post. Takes the full URL; a shorthand name does not match.
	//
	// Set it with Value; this filter does not accept null.
	AuthorProfileURL Filter[string] `json:"author_profile_url,omitzero"`
	// Text in the body of the employee post. E.g.: 'promoted'; '(new role) OR (new position)'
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

// PostEmployeeResponseModel is the PostEmployeeResponseModel schema of the Coresignal API.
type PostEmployeeResponseModel struct {
	ID               *int64                        `json:"id,omitempty"`
	URL              *string                       `json:"url,omitempty"`
	AuthorName       *string                       `json:"author_name,omitempty"`
	AuthorProfileURL *string                       `json:"author_profile_url,omitempty"`
	EmployeeParentID *int64                        `json:"employee_parent_id,omitempty"`
	AuthorHeadline   *string                       `json:"author_headline,omitempty"`
	AuthorPostsCount *int64                        `json:"author_posts_count,omitempty"`
	DatePublished    *string                       `json:"date_published,omitempty"`
	CreatedAt        *string                       `json:"created_at,omitempty"`
	Deleted          *int64                        `json:"deleted,omitempty"`
	UpdatedAt        *string                       `json:"updated_at,omitempty"`
	ProcessedAt      *string                       `json:"processed_at,omitempty"`
	ArticleBody      *string                       `json:"article_body,omitempty"`
	ImageURL         *string                       `json:"image_url,omitempty"`
	Hashtags         []string                      `json:"hashtags,omitempty"`
	Mentions         []PostEmployeeMentionItem     `json:"mentions,omitempty"`
	ReactionCount    *int64                        `json:"reaction_count,omitempty"`
	CommentCount     *int64                        `json:"comment_count,omitempty"`
	Comments         []PostEmployeeCommentItem     `json:"comments,omitempty"`
	ResharedPost     *PostEmployeeResharedPostItem `json:"reshared_post,omitempty"`
}

// PostEmployeeResharedPostItem is the ResharedPostItem schema of the Coresignal API, as the PostEmployee schemas use it.
type PostEmployeeResharedPostItem struct {
	ID               *string  `json:"id,omitempty"`
	URL              *string  `json:"url,omitempty"`
	AuthorName       *string  `json:"author_name,omitempty"`
	AuthorProfileURL *string  `json:"author_profile_url,omitempty"`
	EmployeeParentID *int64   `json:"employee_parent_id,omitempty"`
	CompanyID        *int64   `json:"company_id,omitempty"`
	AuthorHeadline   *string  `json:"author_headline,omitempty"`
	DatePublished    *string  `json:"date_published,omitempty"`
	ArticleBody      *string  `json:"article_body,omitempty"`
	ImageURL         *string  `json:"image_url,omitempty"`
	Hashtags         []string `json:"hashtags,omitempty"`
}
