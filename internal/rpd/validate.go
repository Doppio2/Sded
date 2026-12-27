package rpd

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// MaxHoursPerField keeps arithmetic safe even for unusually large input.
const MaxHoursPerField = 100000

var creditNumber = regexp.MustCompile(`^[0-9]+([,.][0-9]+)?$`)

func InputErrors(p Program) map[string]string {
	fields := make(map[string]string)
	if p.ID < 0 {
		fields["id"] = "Номер черновика должен быть неотрицательным."
	}
	for _, field := range []struct {
		key   string
		value int
	}{
		{"year", p.Year}, {"admissionYear", p.AdmissionYear}, {"course", p.Course},
	} {
		if field.value < 0 {
			fields[field.key] = "Укажите положительное целое число."
		}
	}
	if p.PlannedHours < 0 || p.PlannedHours > MaxHoursPerField {
		fields["plannedHours"] = "Укажите число часов от 0 до 100 000."
	}
	if p.Credits != "" && !validCredits(p.Credits) {
		fields["credits"] = "Укажите положительное число, например 3 или 1,5."
	}
	for i, topic := range p.Topics {
		if topic.Semester < 0 {
			fields[rowKey("topics", i, "semester")] = "Семестр должен быть положительным числом."
		}
		for _, column := range []struct {
			key   string
			value int
		}{
			{"lectures", topic.Lectures}, {"practice", topic.Practice},
			{"lab", topic.Lab}, {"independent", topic.Independent},
			{"consultations", topic.Consultations}, {"attestation", topic.Attestation},
		} {
			if column.value < 0 || column.value > MaxHoursPerField {
				fields[rowKey("topics", i, column.key)] = "Укажите число часов от 0 до 100 000."
			}
		}
	}
	for i, a := range p.Assessments {
		if a.Semester < 0 {
			fields[rowKey("assessments", i, "semester")] = "Семестр должен быть положительным числом."
		}
		if a.Kind != "" && a.Kind != "current" && a.Kind != "intermediate" {
			fields[rowKey("assessments", i, "kind")] = "Выберите вид оценивания."
		}
	}
	for i, resource := range p.Resources {
		switch resource.Kind {
		case "", "primary", "additional", "electronic", "software":
		default:
			fields[rowKey("resources", i, "kind")] = "Выберите вид ресурса."
		}
		if resource.URL != "" && !webURL(resource.URL) {
			fields[rowKey("resources", i, "url")] = "Укажите полный адрес сайта с http:// или https://."
		}
	}
	return fields
}

func ExportErrors(p Program) map[string]string {
	fields := InputErrors(p)
	for _, field := range []struct{ key, value, message string }{
		{"university", p.University, "Укажите университет."},
		{"discipline", p.Discipline, "Укажите название дисциплины."},
		{"directionCode", p.DirectionCode, "Укажите код направления из учебного плана."},
		{"direction", p.Direction, "Укажите название направления подготовки."},
		{"studyForm", p.StudyForm, "Укажите форму обучения."},
		{"credits", p.Credits, "Укажите зачётные единицы по учебному плану."},
		{"goals", p.Goals, "Сформулируйте цель освоения дисциплины."},
		{"tasks", p.Tasks, "Добавьте задачи освоения дисциплины."},
		{"curriculumPart", p.CurriculumPart, "Опишите место дисциплины в ОПОП."},
	} {
		if field.value == "" {
			fields[field.key] = field.message
		}
	}
	if p.PlannedHours == 0 {
		fields["plannedHours"] = "Укажите трудоёмкость по учебному плану."
	}
	checkCompetencies(p.Competencies, fields)
	semesterSet := checkTopics(p, fields)
	checkAssessments(p.Assessments, semesterSet, fields)
	checkResources(p.Resources, fields)
	return fields
}

func checkCompetencies(list []Competency, fields map[string]string) {
	entered := false
	for i, row := range list {
		if blankCompetency(row) {
			continue
		}
		entered = true
		if row.Code == "" {
			fields[rowKey("competencies", i, "code")] = "Укажите код компетенции из ОПОП."
		}
		if row.Indicator == "" {
			fields[rowKey("competencies", i, "indicator")] = "Добавьте индикатор достижения."
		}
		if row.Know == "" && row.Can == "" && row.Master == "" {
			fields[rowKey("competencies", i, "know")] = "Укажите хотя бы один результат обучения."
		}
	}
	if !entered {
		fields["competencies"] = "Добавьте компетенции и результаты обучения."
	}
}

func checkTopics(p Program, fields map[string]string) map[int]bool {
	semesters := make(map[int]bool)
	entered := false
	for i, row := range p.Topics {
		if blankTopic(row) {
			continue
		}
		entered = true
		if row.Semester == 0 {
			fields[rowKey("topics", i, "semester")] = "Укажите семестр."
		}
		if row.Title == "" {
			fields[rowKey("topics", i, "title")] = "Укажите тему или вид работы."
		}
		if row.Semester > 0 {
			semesters[row.Semester] = true
		}
	}
	if !entered {
		fields["topics"] = "Добавьте темы и распределите часы."
		return semesters
	}
	for key := range fields {
		if strings.HasPrefix(key, "topics.") {
			return semesters
		}
	}
	if total, _ := Workload(p); p.PlannedHours > 0 && total.Total != p.PlannedHours {
		fields["topics"] = fmt.Sprintf("По темам получается %d ч., по учебному плану должно быть %d ч.", total.Total, p.PlannedHours)
	}
	return semesters
}

func checkAssessments(list []Assessment, semesters map[int]bool, fields map[string]string) {
	hasIntermediate := false
	for i, row := range list {
		if blankAssessment(row) {
			continue
		}
		if row.Semester == 0 {
			fields[rowKey("assessments", i, "semester")] = "Укажите семестр."
		} else if row.Semester > 0 && len(semesters) > 0 && !semesters[row.Semester] {
			fields[rowKey("assessments", i, "semester")] = "Этого семестра нет в тематическом плане."
		}
		if row.Kind == "" {
			fields[rowKey("assessments", i, "kind")] = "Выберите вид оценивания."
		}
		if row.Form == "" {
			fields[rowKey("assessments", i, "form")] = "Укажите форму контроля."
		}
		if row.Criteria == "" {
			fields[rowKey("assessments", i, "criteria")] = "Добавьте критерии оценивания."
		}
		hasIntermediate = hasIntermediate || row.Kind == "intermediate"
	}
	if !hasIntermediate {
		fields["assessments"] = "Укажите форму промежуточной аттестации."
	}
}

func checkResources(list []Resource, fields map[string]string) {
	entered := false
	for i, row := range list {
		if blankResource(row) {
			continue
		}
		entered = true
		if row.Kind == "" {
			fields[rowKey("resources", i, "kind")] = "Выберите вид ресурса."
		}
		if row.Title == "" {
			fields[rowKey("resources", i, "title")] = "Укажите название ресурса."
		}
	}
	if !entered {
		fields["resources"] = "Укажите литературу или учебные ресурсы."
	}
}

func validCredits(input string) bool {
	if !creditNumber.MatchString(input) {
		return false
	}
	number, err := strconv.ParseFloat(strings.ReplaceAll(input, ",", "."), 64)
	return err == nil && !math.IsInf(number, 0) && number > 0
}

func webURL(value string) bool {
	u, err := url.Parse(value)
	return err == nil && u.Hostname() != "" && u.User == nil && (u.Scheme == "http" || u.Scheme == "https")
}

func rowKey(section string, index int, field string) string {
	return section + "." + strconv.Itoa(index) + "." + field
}
