// Package rpd defines the data and rules of a working program for a discipline.
package rpd

import (
	"cmp"
	"slices"
	"strings"
)

type Program struct {
	ID             int64        `json:"id"`
	UpdatedAt      string       `json:"updatedAt"`
	University     string       `json:"university"`
	Faculty        string       `json:"faculty"`
	Department     string       `json:"department"`
	Discipline     string       `json:"discipline"`
	DirectionCode  string       `json:"directionCode"`
	Direction      string       `json:"direction"`
	Profile        string       `json:"profile"`
	Qualification  string       `json:"qualification"`
	StudyForm      string       `json:"studyForm"`
	Author         string       `json:"author"`
	City           string       `json:"city"`
	Year           int          `json:"year"`
	AdmissionYear  int          `json:"admissionYear"`
	Course         int          `json:"course"`
	Credits        string       `json:"credits"`
	PlannedHours   int          `json:"plannedHours"`
	Goals          string       `json:"goals"`
	Tasks          string       `json:"tasks"`
	CurriculumPart string       `json:"curriculumPart"`
	Prerequisites  string       `json:"prerequisites"`
	Subsequent     string       `json:"subsequent"`
	Methods        string       `json:"methods"`
	Equipment      string       `json:"equipment"`
	Competencies   []Competency `json:"competencies"`
	Topics         []Topic      `json:"topics"`
	Assessments    []Assessment `json:"assessments"`
	Resources      []Resource   `json:"resources"`
}

type Competency struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Indicator   string `json:"indicator"`
	Know        string `json:"know"`
	Can         string `json:"can"`
	Master      string `json:"master"`
}

type Topic struct {
	Semester      int    `json:"semester"`
	Title         string `json:"title"`
	Content       string `json:"content"`
	Control       string `json:"control"`
	Lectures      int    `json:"lectures"`
	Practice      int    `json:"practice"`
	Lab           int    `json:"lab"`
	Independent   int    `json:"independent"`
	Consultations int    `json:"consultations"`
	Attestation   int    `json:"attestation"`
}

type Assessment struct {
	Semester int    `json:"semester"`
	Kind     string `json:"kind"`
	Form     string `json:"form"`
	Examples string `json:"examples"`
	Criteria string `json:"criteria"`
}

type Resource struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Hours struct {
	Lectures      int `json:"lectures"`
	Practice      int `json:"practice"`
	Lab           int `json:"lab"`
	Independent   int `json:"independent"`
	Consultations int `json:"consultations"`
	Attestation   int `json:"attestation"`
	Total         int `json:"total"`
}

type SemesterHours struct {
	Semester int `json:"semester"`
	Hours
}

func TopicTotal(topic Topic) int {
	return topic.Lectures + topic.Practice + topic.Lab + topic.Independent + topic.Consultations + topic.Attestation
}

func Workload(program Program) (Hours, []SemesterHours) {
	var total Hours
	grouped := make(map[int]Hours)
	for _, topic := range program.Topics {
		addHours(&total, topic)
		semester := grouped[topic.Semester]
		addHours(&semester, topic)
		grouped[topic.Semester] = semester
	}
	semesters := make([]SemesterHours, 0, len(grouped))
	for num, hours := range grouped {
		semesters = append(semesters, SemesterHours{Semester: num, Hours: hours})
	}
	slices.SortFunc(semesters, func(a, b SemesterHours) int {
		return cmp.Compare(a.Semester, b.Semester)
	})
	return total, semesters
}

func addHours(hours *Hours, topic Topic) {
	hours.Lectures += topic.Lectures
	hours.Practice += topic.Practice
	hours.Lab += topic.Lab
	hours.Independent += topic.Independent
	hours.Consultations += topic.Consultations
	hours.Attestation += topic.Attestation
	hours.Total += TopicTotal(topic)
}

func Normalize(program *Program) {
	trim(&program.University, &program.Faculty, &program.Department, &program.Discipline, &program.DirectionCode,
		&program.Direction, &program.Profile, &program.Qualification, &program.StudyForm, &program.Author,
		&program.City, &program.Credits, &program.Goals, &program.Tasks, &program.CurriculumPart,
		&program.Prerequisites, &program.Subsequent, &program.Methods, &program.Equipment)
	program.Credits = strings.ReplaceAll(program.Credits, ".", ",")
	for i := range program.Competencies {
		part := &program.Competencies[i]
		trim(&part.Code, &part.Description, &part.Indicator, &part.Know, &part.Can, &part.Master)
	}
	for i := range program.Topics {
		part := &program.Topics[i]
		trim(&part.Title, &part.Content, &part.Control)
	}
	for i := range program.Assessments {
		part := &program.Assessments[i]
		trim(&part.Kind, &part.Form, &part.Examples, &part.Criteria)
	}
	for i := range program.Resources {
		part := &program.Resources[i]
		trim(&part.Kind, &part.Title, &part.URL)
	}
}

func trim(fields ...*string) {
	for _, field := range fields {
		*field = strings.TrimSpace(strings.ReplaceAll(*field, "\r\n", "\n"))
	}
}

// ForExport drops completely unused form rows without changing saved drafts.
func ForExport(program Program) Program {
	program.Competencies = slices.DeleteFunc(slices.Clone(program.Competencies), blankCompetency)
	program.Topics = slices.DeleteFunc(slices.Clone(program.Topics), blankTopic)
	program.Assessments = slices.DeleteFunc(slices.Clone(program.Assessments), blankAssessment)
	program.Resources = slices.DeleteFunc(slices.Clone(program.Resources), blankResource)
	return program
}

func blankCompetency(c Competency) bool {
	return c.Code == "" && c.Description == "" && c.Indicator == "" && c.Know == "" && c.Can == "" && c.Master == ""
}

func blankTopic(t Topic) bool {
	return t.Title == "" && t.Content == "" && t.Control == "" && t.Lectures == 0 && t.Practice == 0 &&
		t.Lab == 0 && t.Independent == 0 && t.Consultations == 0 && t.Attestation == 0
}

func blankAssessment(a Assessment) bool {
	return a.Form == "" && a.Examples == "" && a.Criteria == ""
}

func blankResource(r Resource) bool {
	return r.Title == "" && r.URL == ""
}
