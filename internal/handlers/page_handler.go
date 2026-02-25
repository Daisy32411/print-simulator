package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
	"print-simulator/internal/logger"

	"github.com/julienschmidt/httprouter"
)

func StartPageHandler(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	log := logger.FromContext(r.Context())

	log.Info("Loading start page")

	path := filepath.Join("internal", "public", "html", "start_page.html")

	tmpl, err := template.ParseFiles(path)
	if err != nil {
		log.Error("Failed to parse template",
			"error", err,
			"path", path,
		)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Error("Failed to execute template",
			"error", err,
		)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Debug("Start page rendered successfully")
}