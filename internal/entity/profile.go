package entity

 
type Profile struct {
    Id   string `json:"id"`
    FullName   string `json:"full_name"`
    Title      string `json:"title"`
    Location   string `json:"location"`
    About      string `json:"about"`
    GithubURL  string `json:"github_url"`
    LinkedinURL string `json:"linkedin_url"`
    Email      string `json:"email"`
    Phone      string `json:"phone"`
}
func (Profile) TableName() string {
	return "profile"
}