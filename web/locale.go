package web

import (
	"encoding/json"
	"html/template"

	"github.com/durachyo/personal-website/config"
)

const (
	langRU = "ru"
	langEN = "en"
)

const siteURL = "https://depishev.dpdns.org"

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

func newIndexView(lang string) (indexView, error) {
	all := map[string]pageData{
		langRU: pageFor(langRU),
		langEN: pageFor(langEN),
	}
	raw, err := json.Marshal(all)
	if err != nil {
		return indexView{}, err
	}
	return indexView{
		pageData: pageFor(lang),
		I18n:     template.JS(raw),
	}, nil
}

func pageFor(lang string) pageData {
	if lang == langEN {
		return pageData{
			UserInfo: config.UserInfo{
				Name:        "Danila Epishev",
				Role:        "DevOps · Go · Python · Backend Developer",
				Description: "I build clean, fast services in Go, automate infrastructure, and ship everything to Kubernetes and Docker. I love simple solutions that work without surprises.",
				Email:       "dk3315@ya.ru",
				Telegram:    "depishev",
				GitHub:      "https://github.com/durachyo",
				Skills: []string{
					"Go",
					"Kubernetes",
					"Python",
					"FastAPI",
					"Linux",
					"Docker",
					"Ansible",
					"Terraform",
					"Traefik",
					"Istio",
					"REST API",
					"Git",
				},
				Personal: config.PersonalInfo{
					University:   "RTU MIREA — Russian Technological University",
					GraduateYear: 2023,
					Location:     "Moscow, Russia",
				},
			},
			Lang:      langEN,
			Graduated: "Class of 2023",
			Labels: pageLabels{
				Status:         "open to projects",
				ConsoleStatus:  "available for new projects",
				ContactButton:  "Get in touch",
				Skills:         "Skills",
				Education:      "Education",
				Contacts:       "Contacts",
				EducationLabel: "Higher education",
				FooterMadeWith: "Made with love for Go",
			},
			SwitchLang:  langRU,
			SwitchLabel: "RU",
			SwitchAria:  "Переключить на русский язык",
			SiteURL:     siteURL,
		}
	}

	return pageData{
		UserInfo: config.UserInfo{
			Name:        "Danila Epishev",
			Role:        "DevOps · Go · Python · Backend-разработчик",
			Description: "Собираю аккуратные и быстрые сервисы на Go, автоматизирую инфраструктуру и разворачиваю всё в Kubernetes и Docker. Люблю простые решения, которые работают без сюрпризов.",
			Email:       "dk3315@ya.ru",
			Telegram:    "depishev",
			GitHub:      "https://github.com/durachyo",
			Skills: []string{
				"Go",
				"Kubernetes",
				"Python",
				"FastAPI",
				"Linux",
				"Docker",
				"Ansible",
				"Terraform",
				"Traefik",
				"Istio",
				"REST API",
				"Git",
			},
			Personal: config.PersonalInfo{
				University:   "РТУ МИРЭА – Российский технологический университет",
				GraduateYear: 2023,
				Location:     "Москва, Россия",
			},
		},
		Lang:      langRU,
		Graduated: "2023 год выпуска",
		Labels: pageLabels{
			Status:         "открыт к проектам",
			ConsoleStatus:  "открыт к проектам",
			ContactButton:  "Написать мне",
			Skills:         "Навыки",
			Education:      "Образование",
			Contacts:       "Контакты",
			EducationLabel: "Высшее образование",
			FooterMadeWith: "Сделано с любовью к Go",
		},
		SwitchLang:  langEN,
		SwitchLabel: "EN",
		SwitchAria:  "Switch to English",
		SiteURL:     siteURL,
	}
}
