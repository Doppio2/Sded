// Package rpdsite serves the local working-program editor.
package rpdsite

import (
	"bytes"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"diplom/internal/rpd"
	"diplom/internal/rpddocx"
	"diplom/internal/rpdstore"
)

//go:embed web
var web embed.FS

type Config struct {
	OllamaURL   string
	OllamaModel string
}

type problem struct {
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors,omitempty"`
}

func New(db *sql.DB, config Config) (http.Handler, error) {
	if err := rpdstore.EnsureSchema(db); err != nil {
		return nil, err
	}
	config.OllamaModel = strings.TrimSpace(config.OllamaModel)
	if config.OllamaModel != "" {
		endpoint, err := url.Parse(config.OllamaURL)
		if err != nil || endpoint.Hostname() == "" || endpoint.User != nil ||
			(endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Fragment != "" || endpoint.RawQuery != "" {
			return nil, errors.New("адрес Ollama должен быть HTTP(S)-адресом сервера")
		}
	}
	llmClient := &http.Client{Timeout: 105 * time.Second}
	assets, err := fs.Sub(web, "web")
	if err != nil {
		return nil, err
	}
	index, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(index)
	})
	mux.HandleFunc("GET /rpd-assets/{file}", func(w http.ResponseWriter, r *http.Request) {
		file := r.PathValue("file")
		if file != "styles.css" && file != "app.js" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, assets, file)
	})
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, struct {
			LLMAvailable bool `json:"llmAvailable"`
		}{LLMAvailable: config.OllamaModel != ""})
	})
	mux.HandleFunc("GET /api/sample", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, rpd.Sample())
	})
	mux.HandleFunc("GET /api/programs", func(w http.ResponseWriter, r *http.Request) {
		drafts, err := rpdstore.List(r.Context(), db)
		if err != nil {
			internalError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, drafts)
	})
	mux.HandleFunc("GET /api/programs/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id < 1 {
			notFound(w)
			return
		}
		draft, err := rpdstore.Get(r.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			notFound(w)
			return
		}
		if err != nil {
			internalError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, draft)
	})
	mux.HandleFunc("POST /api/programs", func(w http.ResponseWriter, r *http.Request) {
		program, ok := readProgram(w, r)
		if !ok {
			return
		}
		if fields := rpd.InputErrors(program); len(fields) > 0 {
			fieldErrors(w, "Исправьте отмеченные поля.", fields)
			return
		}
		if err := rpdstore.Save(r.Context(), db, &program); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				notFound(w)
			} else {
				internalError(w, err)
			}
			return
		}
		writeJSON(w, http.StatusOK, program)
	})
	mux.HandleFunc("POST /api/export", func(w http.ResponseWriter, r *http.Request) {
		program, ok := readProgram(w, r)
		if !ok {
			return
		}
		if fields := rpd.ExportErrors(program); len(fields) > 0 {
			fieldErrors(w, "Перед выгрузкой проверьте указанные поля.", fields)
			return
		}
		var output bytes.Buffer
		if err := rpddocx.Write(&output, rpd.ForExport(program)); err != nil {
			internalError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
			"filename": exportName(program.Discipline),
		}))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Length", strconv.Itoa(output.Len()))
		output.WriteTo(w)
	})
	mux.HandleFunc("POST /api/assist", func(w http.ResponseWriter, r *http.Request) {
		if config.OllamaModel == "" {
			writeJSON(w, http.StatusServiceUnavailable, problem{Message: "Модель Ollama не подключена."})
			return
		}
		program, ok := readProgram(w, r)
		if !ok {
			return
		}
		if program.Discipline == "" {
			fieldErrors(w, "Укажите дисциплину, для которой нужен черновик.", map[string]string{
				"discipline": "Укажите название дисциплины.",
			})
			return
		}
		draft, err := suggest(r.Context(), llmClient, config, program)
		if err != nil {
			log.Printf("Ollama: %v", err)
			writeJSON(w, http.StatusBadGateway, problem{
				Message: "Не удалось получить черновик. Проверьте, что Ollama запущена и выбранная модель доступна.",
			})
			return
		}
		writeJSON(w, http.StatusOK, draft)
	})
	return mux, nil
}

func readProgram(w http.ResponseWriter, r *http.Request) (rpd.Program, bool) {
	var program rpd.Program
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, problem{Message: "Отправьте рабочую программу в формате JSON."})
		return program, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&program); err != nil {
		if _, ok := err.(*http.MaxBytesError); ok {
			writeJSON(w, http.StatusRequestEntityTooLarge, problem{Message: "Объём данных превышает 1 МБ."})
		} else {
			writeJSON(w, http.StatusBadRequest, problem{Message: "Не удалось прочитать данные рабочей программы."})
		}
		return program, false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, problem{Message: "В запросе должна быть одна рабочая программа."})
		return program, false
	}
	rpd.Normalize(&program)
	return program, true
}

func notFound(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, problem{Message: "Черновик РПД не найден."})
}

func internalError(w http.ResponseWriter, err error) {
	log.Print(err)
	writeJSON(w, http.StatusInternalServerError, problem{Message: "Операция завершилась ошибкой. Попробуйте ещё раз."})
}

func fieldErrors(w http.ResponseWriter, message string, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, problem{Message: message, Errors: fields})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func exportName(discipline string) string {
	safe := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '-'
		}
		return r
	}, discipline)
	name := []rune(safe)
	if len(name) > 90 {
		name = name[:90]
	}
	return fmt.Sprintf("РПД - %s.docx", strings.TrimRight(string(name), " ."))
}
