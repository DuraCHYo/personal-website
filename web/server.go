package web

import (
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/durachyo/personal-website/config"
)

//go:embed assets
var assetsFS embed.FS

//go:embed templates/index.html
var templatesFS embed.FS

var tmpl = template.Must(template.ParseFS(templatesFS, "templates/index.html"))

func index(w http.ResponseWriter, r *http.Request) {
	data := config.UserInfo{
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
		Personal     : config.PersonalInfo{
			University  : "РТУ МИРЭА – Российский технологический университет",
			GraduateYear: 2023,
			Location    : "Москва, Россия",
		},
	}
	if err := tmpl.Execute(w, data); err != nil {
		slog.Error("Failed to execute template", "error", err)
	}
}

func Run() {
	assets, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()

	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("/", index)

	slog.Info("Starting server at port 8080")
	err = http.ListenAndServe(":8080", withLogging(mux))
	if err != nil {
		slog.Error("Failed to start server", "error", err)
	}
}
