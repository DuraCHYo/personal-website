package web

import (
	"html/template"

	"github.com/durachyo/personal-website/pkg/config"
)

type pageLabels struct {
	Status         string
	ConsoleStatus  string
	ContactButton  string
	Skills         string
	Education      string
	Contacts       string
	EducationLabel string
	FooterMadeWith string
}

type pageData struct {
	config.UserInfo
	Lang        string
	Labels      pageLabels
	Graduated   string
	SwitchLang  string
	SwitchLabel string
	SwitchAria  string
	SiteURL     string
}

type indexView struct {
	pageData
	I18n template.JS
}
