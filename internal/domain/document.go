package domain

import (
	"strings"
	"time"
)

type Template struct {
	ID            string
	Name          string
	Description   string
	DocumentTitle string
	Cover         bool
	sections      map[string]bool
}

type Section struct {
	ID    string
	Title string
	Text  string
}

type Draft struct {
	ID          int64
	TemplateID  string
	University  string
	Faculty     string
	Department  string
	WorkNumber  string
	Discipline  string
	Topic       string
	Audience    string
	Level       string
	Minutes     int
	Constraints string
	Sections    []Section
	UpdatedAt   time.Time
}

const (
	FormalTemplate  = "formal"
	CompactTemplate = "compact"
	LabTemplate     = "lab"
	TaskTemplate    = "task"
)

// Section rules map a section ID to whether its text is required for export.
var practicalSections = map[string]bool{
	"goal": true, "theory": true, "steps": true, "tasks": true, "questions": true,
}

var layouts = [...]Template{
	{
		ID:            FormalTemplate,
		Name:          "С титульным листом",
		Description:   "Методические указания с отдельной первой страницей.",
		DocumentTitle: "Методические указания к практической работе",
		Cover:         true,
		sections:      practicalSections,
	},
	{
		ID:            CompactTemplate,
		Name:          "С компактной шапкой",
		Description:   "Реквизиты и текст указаний начинаются на одной странице.",
		DocumentTitle: "Методические указания к практической работе",
		sections:      practicalSections,
	},
	{
		ID:            LabTemplate,
		Name:          "Лабораторная работа",
		Description:   "Среда, исходные данные, порядок выполнения и требования к отчёту.",
		DocumentTitle: "Лабораторная работа",
		sections: map[string]bool{
			"goal": true, "theory": false, "environment": true, "steps": true,
			"tasks": true, "results": false, "questions": false, "submission": true,
		},
	},
	{
		ID:            TaskTemplate,
		Name:          "Карточка задания",
		Description:   "Краткое задание с контрольными вопросами и условиями сдачи.",
		DocumentTitle: "Практическое задание",
		sections: map[string]bool{
			"goal": false, "tasks": true, "results": false, "questions": false, "submission": false,
		},
	},
}

var sectionDefinitions = [...]Section{
	{ID: "goal", Title: "Цель работы"},
	{ID: "theory", Title: "Краткая теория"},
	{ID: "environment", Title: "Инструменты и исходные данные"},
	{ID: "steps", Title: "Порядок выполнения"},
	{ID: "tasks", Title: "Практические задания"},
	{ID: "results", Title: "Ожидаемый результат"},
	{ID: "questions", Title: "Контрольные вопросы"},
	{ID: "submission", Title: "Требования к сдаче"},
}

func Templates() []Template {
	return append([]Template(nil), layouts[:]...)
}

func LookupTemplate(id string) (Template, bool) {
	for _, layout := range layouts {
		if layout.ID == id {
			return layout, true
		}
	}
	return Template{}, false
}

func HasTemplate(id string) bool {
	_, ok := LookupTemplate(id)
	return ok
}

func SectionRule(templateID, sectionID string) (visible, required bool) {
	layout, _ := LookupTemplate(templateID)
	required, visible = layout.sections[sectionID]
	return visible, required
}

func SectionTemplates(sectionID string, requiredOnly bool) string {
	var ids []string
	for _, layout := range layouts {
		required, visible := layout.sections[sectionID]
		if visible && (!requiredOnly || required) {
			ids = append(ids, layout.ID)
		}
	}
	return strings.Join(ids, " ")
}

func RestoreSections(draft Draft) Draft {
	values := make(map[string]string, len(draft.Sections))
	for _, section := range draft.Sections {
		values[section.ID] = section.Text
	}
	draft.Sections = append([]Section(nil), sectionDefinitions[:]...)
	for i := range draft.Sections {
		draft.Sections[i].Text = values[draft.Sections[i].ID]
	}
	return draft
}

func Title(draft Draft) string {
	layout, _ := LookupTemplate(draft.TemplateID)
	if draft.WorkNumber == "" {
		return layout.DocumentTitle
	}
	return layout.DocumentTitle + " №\u00a0" + draft.WorkNumber
}

func NewDraft(templateID string) Draft {
	if !HasTemplate(templateID) {
		templateID = FormalTemplate
	}
	return RestoreSections(Draft{
		TemplateID: templateID,
		Sections: []Section{{
			ID: "steps", Text: "Ознакомьтесь с заданием и исходными материалами.\nВыполните задания в указанном порядке.\nПроверьте результаты и подготовьте их к представлению.",
		}},
	})
}

func SampleDraft(templateID string) Draft {
	draft := NewDraft(templateID)
	draft.University = "Астраханский государственный университет им. В.Н. Татищева"
	draft.Faculty = "Факультет цифровых технологий и кибербезопасности"
	draft.Department = "Кафедра информационных технологий"
	draft.WorkNumber = "1"
	draft.Discipline = "Базы данных"
	draft.Topic = "Запросы SELECT в SQL"
	draft.Audience = "Студенты 2 курса"
	draft.Level = "Знакомы с таблицами и типами данных"
	draft.Minutes = 90
	draft.Constraints = "Используйте учебную базу SQLite и запросы на выборку данных."
	text := map[string]string{
		"goal":        "Научиться получать данные из таблицы, задавать условия отбора и сортировать результат запроса.",
		"theory":      "SELECT задаёт столбцы результата, FROM указывает исходную таблицу, WHERE задаёт условие отбора, а ORDER BY определяет порядок строк.",
		"environment": "Учебная база SQLite, редактор SQL и таблица students со столбцами id, name и group_code.",
		"steps":       "1. Откройте учебную базу и изучите таблицу students.\n2. Выполните запросы из раздела с заданиями.\n3. Проверьте столбцы, условия отбора и порядок строк.",
		"tasks":       "1. Выведите имена и коды групп всех студентов.\n2. Выведите студентов выбранной группы с помощью WHERE.\n3. Отсортируйте полученный список по имени.",
		"results":     "Три запроса и их результаты. Последний запрос возвращает студентов выбранной группы в порядке возрастания имени.",
		"questions":   "1. Для чего используется WHERE?\n2. Как отсортировать строки по убыванию?\n3. Что изменится, если убрать ORDER BY?",
		"submission":  "Приложите файл с запросами и короткий отчёт с результатами. Под каждым результатом укажите, какую проверку вы выполнили.",
	}
	for i := range draft.Sections {
		draft.Sections[i].Text = text[draft.Sections[i].ID]
	}
	return draft
}
