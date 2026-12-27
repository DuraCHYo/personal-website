package web

import (
	"context"
	"encoding/json"
	"html/template"
	"log/slog"
	"time"

	"github.com/durachyo/personal-website/internal/cache"
	"github.com/durachyo/personal-website/pkg/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	langRU = "ru"
	langEN = "en"
)

const (
	siteURL              = "https://depishev.dpdns.org"
	skillsCacheTTL       = 5 * time.Minute
	skillsCacheOpTimeout = 500 * time.Millisecond
)

var defaultSkills = []string{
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
	"GitOps",
	"Observability",
	"VictoriaMetrics · Logs · Traces",
	"ELK/OpenSearch",
}

func newIndexView(ctx context.Context, lang string, pool *pgxpool.Pool, skillsCache *cache.Client) (indexView, error) {
	skills, err := loadSkills(ctx, pool, skillsCache)
	if err != nil {
		slog.Error("Failed to load skills from database, using fallback", "error", err)
		skills = defaultSkills
	}
	all := map[string]pageData{
		langRU: pageFor(langRU, skills),
		langEN: pageFor(langEN, skills),
	}
	raw, err := json.Marshal(all)
	if err != nil {
		return indexView{}, err
	}
	return indexView{
		pageData: pageFor(lang, skills),
		I18n:     template.JS(raw),
	}, nil
}

func loadSkills(ctx context.Context, pool *pgxpool.Pool, skillsCache *cache.Client) ([]string, error) {
	if skillsCache != nil {
		cacheCtx, cancel := context.WithTimeout(ctx, skillsCacheOpTimeout)
		skills, err := skillsCache.GetSkills(cacheCtx)
		cancel()
		if err != nil {
			slog.Warn("Failed to read skills from cache, using postgres", "error", err)
		} else if len(skills) > 0 {
			return skills, nil
		}
	}

	skills, err := querySkills(ctx, pool)
	if err != nil {
		return nil, err
	}

	if skillsCache != nil {
		cacheCtx, cancel := context.WithTimeout(ctx, skillsCacheOpTimeout)
		err := skillsCache.SetSkills(cacheCtx, skills, skillsCacheTTL)
		cancel()
		if err != nil {
			slog.Warn("Failed to cache skills", "error", err)
		}
	}
	return skills, nil
}

func querySkills(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	rows, err := pool.Query(ctx, "SELECT name FROM skills ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	skills := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		skills = append(skills, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return skills, nil
}

func pageFor(lang string, skills []string) pageData {
	if lang == langEN {
		return pageData{
			Name:        "Danila Epishev",
			Role:        "DevOps · Go · Python · Backend Developer",
			Description: "I build clean, fast services in Go, automate infrastructure, and ship everything to Kubernetes and Docker. I love simple solutions that work without surprises.",
			Email:       "dk3315@ya.ru",
			Telegram:    "depishev",
			GitHub:      "https://github.com/durachyo",
			Skills:      skills,
			Personal: config.PersonalInfo{
				University:   "RTU MIREA — Russian Technological University",
				GraduateYear: 2023,
				Location:     "Moscow, Russia",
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
		Name:        "Danila Epishev",
		Role:        "DevOps · Go · Python · Backend-разработчик",
		Description: "Собираю аккуратные и быстрые сервисы на Go, автоматизирую инфраструктуру и разворачиваю всё в Kubernetes и Docker. Люблю простые решения, которые работают без сюрпризов.",
		Email:       "dk3315@ya.ru",
		Telegram:    "depishev",
		GitHub:      "https://github.com/durachyo",
		Skills:      skills,
		Personal: config.PersonalInfo{
			University:   "РТУ МИРЭА – Российский технологический университет",
			GraduateYear: 2023,
			Location:     "Москва, Россия",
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
