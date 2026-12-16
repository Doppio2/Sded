package site

import (
	"bytes"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"diplom/internal/domain"
	"diplom/internal/exportdocx"
	"diplom/internal/storage"
)

//go:embed web
var web embed.FS

type page struct {
	Draft     domain.Draft
	Template  domain.Template
	Title     string
	Templates []domain.Template
	Drafts    []domain.Draft
	Duration  string
	Errors    map[string]string
	Notice    string
}

func New(db *sql.DB) (http.Handler, error) {
	view, err := template.New("index.html").Funcs(template.FuncMap{
		"sectionLayouts": domain.SectionTemplates,
		"sectionVisible": func(layout, section string) bool {
			visible, _ := domain.SectionRule(layout, section)
			return visible
		},
		"sectionRequired": func(layout, section string) bool {
			_, required := domain.SectionRule(layout, section)
			return required
		},
	}).ParseFS(web, "web/index.html")
	if err != nil {
		return nil, fmt.Errorf("загрузка веб-шаблона: %w", err)
	}
	assets, err := fs.Sub(web, "web")
	if err != nil {
		return nil, err
	}

	render := func(w http.ResponseWriter, r *http.Request, status int, data page) {
		data.Templates = domain.Templates()
		data.Template, _ = domain.LookupTemplate(data.Draft.TemplateID)
		data.Title = domain.Title(data.Draft)
		drafts, err := storage.List(r.Context(), db)
		if err != nil {
			serverError(w, err)
			return
		}
		data.Drafts = drafts
		var body bytes.Buffer
		if err := view.ExecuteTemplate(&body, "index.html", data); err != nil {
			serverError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		body.WriteTo(w)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		data := page{Draft: domain.NewDraft(query.Get("template"))}
		if raw := query.Get("draft"); raw != "" {
			id, parseErr := strconv.ParseInt(raw, 10, 64)
			if parseErr != nil || id < 1 {
				render(w, r, http.StatusBadRequest, missingDraft(data))
				return
			}
			draft, getErr := storage.Get(r.Context(), db, id)
			if errors.Is(getErr, sql.ErrNoRows) {
				render(w, r, http.StatusNotFound, missingDraft(data))
				return
			}
			if getErr != nil {
				serverError(w, getErr)
				return
			}
			data.Draft = domain.RestoreSections(draft)
			if query.Get("saved") == "1" {
				data.Notice = "Черновик сохранён."
			}
		} else if query.Get("sample") == "1" {
			data.Draft = domain.SampleDraft(data.Draft.TemplateID)
			data.Notice = "Открыт пример заполнения. Его можно изменить и сохранить как черновик."
		}
		if data.Draft.Minutes > 0 {
			data.Duration = strconv.Itoa(data.Draft.Minutes)
		}
		render(w, r, http.StatusOK, data)
	})
	mux.HandleFunc("POST /save", func(w http.ResponseWriter, r *http.Request) {
		data, err := readForm(w, r)
		if err != nil {
			http.Error(w, "Не удалось прочитать данные формы.", http.StatusBadRequest)
			return
		}
		if len(data.Errors) != 0 {
			if data.Errors["form"] == "" {
				data.Errors["form"] = "Исправьте отмеченные поля и сохраните черновик ещё раз."
			}
			render(w, r, http.StatusUnprocessableEntity, data)
			return
		}
		id, err := storage.Save(r.Context(), db, data.Draft)
		if errors.Is(err, sql.ErrNoRows) {
			render(w, r, http.StatusNotFound, missingDraft(data))
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		http.Redirect(w, r, "/?draft="+strconv.FormatInt(id, 10)+"&saved=1", http.StatusSeeOther)
	})
	mux.HandleFunc("POST /export", func(w http.ResponseWriter, r *http.Request) {
		data, err := readForm(w, r)
		if err != nil {
			http.Error(w, "Не удалось прочитать данные формы.", http.StatusBadRequest)
			return
		}
		checkExport(&data)
		if len(data.Errors) != 0 {
			if data.Errors["form"] == "" {
				data.Errors["form"] = "Для выгрузки заполните отмеченные поля и разделы."
			}
			render(w, r, http.StatusUnprocessableEntity, data)
			return
		}
		var output bytes.Buffer
		if err := exportdocx.Write(&output, data.Draft); err != nil {
			serverError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
			"filename": exportName(domain.Title(data.Draft), data.Draft.Topic),
		}))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Length", strconv.Itoa(output.Len()))
		output.WriteTo(w)
	})
	mux.HandleFunc("GET /assets/{file}", func(w http.ResponseWriter, r *http.Request) {
		file := r.PathValue("file")
		if file != "styles.css" && file != "app.js" {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, assets, file)
	})
	return mux, nil
}

func readForm(w http.ResponseWriter, r *http.Request) (page, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		return page{}, err
	}
	value := func(name string) string {
		return strings.TrimSpace(strings.ReplaceAll(r.PostForm.Get(name), "\r\n", "\n"))
	}
	templateID := value("template")
	data := page{Draft: domain.NewDraft(templateID), Errors: make(map[string]string)}
	if !domain.HasTemplate(templateID) {
		data.Errors["template"] = "Выберите один из вариантов оформления."
	}
	if raw := value("id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 0 {
			data.Errors["form"] = "Не удалось определить номер черновика."
		} else {
			data.Draft.ID = id
		}
	}
	data.Draft.University = value("university")
	data.Draft.Faculty = value("faculty")
	data.Draft.Department = value("department")
	data.Draft.WorkNumber = value("work_number")
	data.Draft.Discipline = value("discipline")
	data.Draft.Topic = value("topic")
	data.Draft.Audience = value("audience")
	data.Draft.Level = value("level")
	data.Draft.Constraints = value("constraints")
	data.Duration = value("minutes")
	if data.Duration != "" {
		minutes, err := strconv.ParseInt(data.Duration, 10, 32)
		if err != nil || minutes < 1 {
			data.Errors["minutes"] = "Укажите длительность целым положительным числом."
		} else {
			data.Draft.Minutes = int(minutes)
		}
	}
	for i := range data.Draft.Sections {
		section := &data.Draft.Sections[i]
		section.Text = value(section.ID)
	}
	return data, nil
}

func checkExport(data *page) {
	draft := data.Draft
	type requiredField struct{ field, value, message string }
	required := []requiredField{
		{"discipline", draft.Discipline, "Укажите дисциплину."},
		{"topic", draft.Topic, "Укажите тему работы."},
	}
	if draft.TemplateID != domain.TaskTemplate {
		required = append(required,
			requiredField{"audience", draft.Audience, "Укажите аудиторию."},
			requiredField{"level", draft.Level, "Укажите уровень подготовки."},
			requiredField{"minutes", data.Duration, "Укажите длительность занятия."},
		)
	}
	for _, field := range required {
		if field.value == "" {
			data.Errors[field.field] = field.message
		}
	}
	for _, section := range draft.Sections {
		_, required := domain.SectionRule(draft.TemplateID, section.ID)
		if required && section.Text == "" {
			data.Errors[section.ID] = "Заполните этот раздел для выгрузки."
		}
	}
}

func missingDraft(data page) page {
	if data.Errors == nil {
		data.Errors = make(map[string]string)
	}
	data.Errors["form"] = "Черновик не найден. Откройте сохранённый черновик или создайте новый."
	return data
}

func exportName(title, topic string) string {
	safe := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '-'
		}
		return r
	}, title+" — "+topic)
	runes := []rune(safe)
	if len(runes) > 80 {
		safe = string(runes[:80])
	}
	return strings.TrimRight(safe, " .") + ".docx"
}

func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Внутренняя ошибка. Попробуйте ещё раз.", http.StatusInternalServerError)
}
