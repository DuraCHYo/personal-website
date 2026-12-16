package config

type WebSiteInfo struct {
	Title string
}

type PersonalInfo struct {
	University   string
	GraduateYear int
	Location     string
}

type UserInfo struct {
	Name        string
	Role        string
	Description string
	Email       string
	GitHub      string
	Telegram    string
	Skills      []string
	Personal    PersonalInfo
}
