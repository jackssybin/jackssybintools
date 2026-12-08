package resource

import "time"

type Resource struct {
	ID               int64    `json:"id"`
	Slug             string   `json:"slug"`
	Type             string   `json:"type"`
	Title            string   `json:"title"`
	Summary          string   `json:"summary"`
	Detail           string   `json:"detail"`
	CoverURL         string   `json:"coverUrl"`
	Status           string   `json:"status"`
	DownloadPolicy   string   `json:"downloadPolicy"`
	Keyword          string   `json:"keyword"`
	SEOTitle         string   `json:"seoTitle"`
	SEODescription   string   `json:"seoDescription"`
	SourceName       string   `json:"sourceName"`
	SourceURL        string   `json:"sourceUrl"`
	LicenseName      string   `json:"licenseName"`
	LicenseURL       string   `json:"licenseUrl"`
	ChangeNote       string   `json:"changeNote"`
	Featured         bool     `json:"featured"`
	CurrentVersionID *int64   `json:"currentVersionId"`
	CategoryIDs      []int64  `json:"categoryIds"`
	TagIDs           []int64  `json:"tagIds"`
	CurrentVersion   *Version `json:"currentVersion,omitempty"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedAt        string   `json:"updatedAt"`
	PublishedAt      *string  `json:"publishedAt"`
}

type Input struct {
	Slug           string  `json:"slug"`
	Type           string  `json:"type"`
	Title          string  `json:"title"`
	Summary        string  `json:"summary"`
	Detail         string  `json:"detail"`
	CoverURL       string  `json:"coverUrl"`
	DownloadPolicy string  `json:"downloadPolicy"`
	Keyword        string  `json:"keyword"`
	SEOTitle       string  `json:"seoTitle"`
	SEODescription string  `json:"seoDescription"`
	SourceName     string  `json:"sourceName"`
	SourceURL      string  `json:"sourceUrl"`
	LicenseName    string  `json:"licenseName"`
	LicenseURL     string  `json:"licenseUrl"`
	ChangeNote     string  `json:"changeNote"`
	Featured       bool    `json:"featured"`
	VersionLabel   string  `json:"versionLabel"`
	UpstreamCommit string  `json:"upstreamCommit"`
	CategoryIDs    []int64 `json:"categoryIds"`
	TagIDs         []int64 `json:"tagIds"`
}

type Version struct {
	ID             int64             `json:"id"`
	Label          string            `json:"label"`
	UpstreamCommit string            `json:"upstreamCommit"`
	ChangeNote     string            `json:"changeNote"`
	Files          []File            `json:"files"`
	CloudDrive     *CloudDrivePublic `json:"cloudDrive,omitempty"`
}

type File struct {
	ID          int64  `json:"id"`
	Format      string `json:"format"`
	DisplayName string `json:"displayName"`
	SizeBytes   int64  `json:"sizeBytes"`
	SHA256      string `json:"sha256"`
}

type CloudDriveInput struct {
	Platform       string `json:"platform"`
	ShareURL       string `json:"shareUrl"`
	ExtractionCode string `json:"extractionCode"`
	Channel        string `json:"channel"`
	ReplyMode      string `json:"replyMode"`
}

type CloudDrivePublic struct {
	Platform          string `json:"platform"`
	ShareURLHost      string `json:"shareUrlHost"`
	HasExtractionCode bool   `json:"hasExtractionCode"`
	Channel           string `json:"channel"`
	ReplyMode         string `json:"replyMode"`
}

type Taxonomy struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	SortOrder int    `json:"sortOrder,omitempty"`
	Status    string `json:"status"`
}

type Snapshot struct {
	Resources   []Resource `json:"resources"`
	Categories  []Taxonomy `json:"categories"`
	GeneratedAt time.Time  `json:"generatedAt"`
}
