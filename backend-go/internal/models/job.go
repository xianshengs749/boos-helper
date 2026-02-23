package models

import "time"

type JobItem struct {
	EncryptJobID    string    `json:"encryptJobId"`
	SecurityID      string    `json:"securityId"`
	LID             string    `json:"lid"`
	JobName         string    `json:"jobName,omitempty"`
	SalaryDesc      string    `json:"salaryDesc,omitempty"`
	CityName        string    `json:"cityName,omitempty"`
	AreaDistrict    string    `json:"areaDistrict,omitempty"`
	BrandName       string    `json:"brandName,omitempty"`
	BrandScaleName  string    `json:"brandScaleName,omitempty"`
	BrandIndustry   string    `json:"brandIndustry,omitempty"`
	ExperienceName  string    `json:"experienceName,omitempty"`
	DegreeName      string    `json:"degreeName,omitempty"`
	Labels          []string  `json:"labels,omitempty"`
	BossName        string    `json:"bossName,omitempty"`
	BossTitle       string    `json:"bossTitle,omitempty"`
	ActiveTimeDesc  string    `json:"activeTimeDesc,omitempty"`
	PostDescription string    `json:"postDescription,omitempty"`
	Address         string    `json:"address,omitempty"`
	CrawledAt       time.Time `json:"crawledAt"`
	Source          string    `json:"source"`
}

type JobBatchPayload struct {
	Source   string    `json:"source"`
	Page     int       `json:"page"`
	PageSize int       `json:"pageSize"`
	HasMore  bool      `json:"hasMore"`
	Items    []JobItem `json:"items"`
}

type QueryFilter struct {
	Q      string
	City   string
	Brand  string
	Limit  int
	Offset int
}

type SimilarRequest struct {
	Embedding []float32 `json:"embedding"`
	TopK      int       `json:"topK"`
	City      string    `json:"city,omitempty"`
	Brand     string    `json:"brand,omitempty"`
}

type UpdateEmbeddingRequest struct {
	EncryptJobID string    `json:"encryptJobId"`
	Embedding    []float32 `json:"embedding"`
}
