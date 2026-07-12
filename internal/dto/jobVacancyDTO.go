package dto

type JobVacancyRequest struct {
	Location       string   `json:"location" binding:"required"`
	Position       string   `json:"position" binding:"required"`
	JobType        string   `json:"jobType" binding:"required"`
	Description    string   `json:"description" binding:"required"`
	Qualifications []string `json:"qualifications" binding:"required"`
	PublishedDate  string   `json:"publishedDate" binding:"required"`
	ClosedDate     string   `json:"closedDate" binding:"required"`
}

type JobVacancyInfo struct {
	ID               string   `json:"id"`
	CompanyProfileID string   `json:"companyProfileId"`
	Picture          string   `json:"picture,omitempty"`
	CompanyName      string   `json:"companyName"`
	Location         string   `json:"location"`
	Position         string   `json:"position"`
	JobType          string   `json:"jobType"`
	Description      string   `json:"description"`
	Qualification    []string `json:"qualification"`
	PublishedDate    string   `json:"publishedDate"`
	ClosedDate       string   `json:"closedDate"`
}

type DataJobVacancy struct {
	Count int              `json:"count"`
	Data  []JobVacancyInfo `json:"data"`
}
