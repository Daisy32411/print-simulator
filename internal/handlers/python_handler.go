package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
	"print-simulator/internal/logger"

	"github.com/julienschmidt/httprouter"
)

func PythonHandler(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	log := logger.FromContext(r.Context())

	log.Info("Loading Python page",
		"ip", r.RemoteAddr,
		"user_agent", r.UserAgent(),
	)

	const tmplPath = "internal/public/html/python.html"
	fullPath := filepath.Join(tmplPath)

	tmpl, err := template.ParseFiles(fullPath)
	if err != nil {
		log.Error("Failed to parse template", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Error("Falied to execute template", "error", err)	
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Debug("Page rendered successfully")
}
