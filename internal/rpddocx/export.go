// Package rpddocx writes editable working programs of academic disciplines.
package rpddocx

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"diplom/internal/rpd"
)

// Write serializes a working program as an editable Word document.
func Write(w io.Writer, program rpd.Program) error {
	var body strings.Builder
	body.WriteString(xml.Header)
	body.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>`)
	total, semesters := rpd.Workload(program)
	writeCover(&body, program, semesters)
	paragraph(&body, "FirstHeading", "1. Цели и задачи освоения дисциплины")
	labeledText(&body, "Цели", program.Goals)
	labeledText(&body, "Задачи", program.Tasks)

	paragraph(&body, "Heading1", "2. Место дисциплины в структуре ОПОП")
	labeledText(&body, "Часть образовательной программы", program.CurriculumPart)
	labeledText(&body, "Предшествующие дисциплины", program.Prerequisites)
	labeledText(&body, "Последующие дисциплины", program.Subsequent)

	writeCompetencies(&body, program.Competencies)
	writeWorkload(&body, program.Topics, program.Credits, total, semesters)
	writeAssessment(&body, program.Assessments)

	paragraph(&body, "Heading1", "6. Учебно-методическое и информационное обеспечение")
	writeResources(&body, program.Resources)

	paragraph(&body, "Heading1", "7. Методические указания по освоению дисциплины")
	paragraph(&body, "Normal", program.Methods)
	paragraph(&body, "Heading1", "8. Материально-техническое обеспечение")
	paragraph(&body, "Normal", program.Equipment)

	body.WriteString(`<w:sectPr><w:footerReference w:type="default" r:id="rId2"/><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1417" w:header="567" w:footer="567" w:gutter="0"/><w:titlePg/></w:sectPr></w:body></w:document>`)
	return writePackage(w, body.String())
}

func writeCover(out *strings.Builder, program rpd.Program, semesters []rpd.SemesterHours) {
	for _, name := range []string{program.University, program.Faculty, program.Department} {
		if strings.TrimSpace(name) != "" {
			paragraph(out, "Institution", name)
		}
	}
	paragraph(out, "Title", "РАБОЧАЯ ПРОГРАММА ДИСЦИПЛИНЫ")
	paragraph(out, "Discipline", program.Discipline)

	semesterNumbers := make([]string, 0, len(semesters))
	for _, semester := range semesters {
		semesterNumbers = append(semesterNumbers, optionalNumber(semester.Semester))
	}
	var fields [][]string
	for _, field := range [][2]string{
		{"Направление подготовки", strings.TrimSpace(program.DirectionCode + " " + program.Direction)},
		{"Направленность (профиль)", program.Profile},
		{"Квалификация", program.Qualification},
		{"Форма обучения", program.StudyForm},
		{"Год приёма", optionalNumber(program.AdmissionYear)},
		{"Курс", optionalNumber(program.Course)},
		{"Семестры обучения", strings.Join(semesterNumbers, ", ")},
		{"Составитель", program.Author},
	} {
		if strings.TrimSpace(field[1]) != "" {
			fields = append(fields, []string{field[0], field[1]})
		}
	}
	if len(fields) != 0 {
		table(out, []column{{"Реквизиты", 3150, false}, {"Сведения", 6205, false}}, fields)
	}
	place := strings.TrimSpace(program.City)
	year := optionalNumber(program.Year)
	if place != "" && year != "" {
		place += ", " + year
	} else {
		place += year
	}
	if place != "" {
		paragraph(out, "City", place)
	}
}

func writeCompetencies(out *strings.Builder, competencies []rpd.Competency) {
	paragraph(out, "Heading1", "3. Планируемые результаты обучения")
	rows := make([][]string, 0, len(competencies))
	described := make(map[string]bool)
	for _, competency := range competencies {
		if competency.Description != "" {
			description := competency.Code + " — " + competency.Description
			if !described[description] {
				paragraph(out, "Normal", description)
				described[description] = true
			}
		}
		rows = append(rows, []string{competency.Code, competency.Indicator, competency.Know, competency.Can, competency.Master})
	}
	table(out, []column{
		{"Код", 1060, false},
		{"Индикатор достижения", 2255, false},
		{"Знать", 2005, false},
		{"Уметь", 2005, false},
		{"Владеть", 2030, false},
	}, rows)
}

func writeWorkload(out *strings.Builder, topics []rpd.Topic, credits string, total rpd.Hours, semesters []rpd.SemesterHours) {
	paragraph(out, "Heading1", "4. Структура и содержание дисциплины")
	workload := fmt.Sprintf("Общая трудоёмкость в академических часах составляет %d.", total.Total)
	if credits != "" {
		workload = fmt.Sprintf("Общая трудоёмкость составляет %s з. е. (%d акад. ч.).", credits, total.Total)
	}
	paragraph(out, "Normal", workload)
	paragraph(out, "TableNote", "Л — лекции, ПЗ — практические занятия, ЛР — лабораторные работы, СР — самостоятельная работа, Конс. — консультации, Атт. — аттестация.")
	paragraph(out, "Heading2", "Распределение часов по семестрам")
	rows := make([][]string, 0, len(semesters)+1)
	for _, semester := range semesters {
		rows = append(rows, append([]string{strconv.Itoa(semester.Semester)}, hourCells(semester.Hours)...))
	}
	rows = append(rows, append([]string{"Всего"}, hourCells(total)...))
	table(out, []column{
		{"Семестр", 1335, false},
		{"Л", 895, true},
		{"ПЗ", 895, true},
		{"ЛР", 895, true},
		{"СР", 895, true},
		{"Конс.", 1300, true},
		{"Атт.", 1300, true},
		{"Итого", 1840, true},
	}, rows)

	paragraph(out, "Heading2", "Тематический план")
	rows = make([][]string, 0, len(topics))
	for _, topic := range topics {
		rows = append(rows, []string{
			strconv.Itoa(topic.Semester), joinLines(topic.Title, topic.Content),
			strconv.Itoa(topic.Lectures), strconv.Itoa(topic.Practice), strconv.Itoa(topic.Lab),
			strconv.Itoa(topic.Independent), strconv.Itoa(topic.Consultations),
			strconv.Itoa(topic.Attestation), strconv.Itoa(rpd.TopicTotal(topic)), topic.Control,
		})
	}
	table(out, []column{
		{"Семестр", 1080, true},
		{"Раздел или тема", 2520, false},
		{"Л", 490, true},
		{"ПЗ", 490, true},
		{"ЛР", 490, true},
		{"СР", 490, true},
		{"Конс.", 690, true},
		{"Атт.", 690, true},
		{"Итого", 900, true},
		{"Контроль", 1515, false},
	}, rows)
}

func writeAssessment(out *strings.Builder, assessments []rpd.Assessment) {
	paragraph(out, "Heading1", "5. Фонд оценочных средств")
	rows := make([][]string, 0, len(assessments))
	for _, assessment := range assessments {
		kind := "Текущий контроль"
		if assessment.Kind == "intermediate" {
			kind = "Промежуточная аттестация"
		}
		rows = append(rows, []string{
			strconv.Itoa(assessment.Semester), joinLines(kind, assessment.Form),
			assessment.Examples, assessment.Criteria,
		})
	}
	table(out, []column{
		{"Семестр", 1090, true},
		{"Вид и форма контроля", 1765, false},
		{"Примеры оценочных средств", 3250, false},
		{"Критерии оценивания", 3250, false},
	}, rows)
}

func writeResources(out *strings.Builder, resources []rpd.Resource) {
	groups := [...]struct{ kind, title string }{
		{"primary", "Основная литература"},
		{"additional", "Дополнительная литература"},
		{"electronic", "Электронные ресурсы"},
		{"software", "Программное обеспечение"},
	}
	rows := make([][]string, 0, len(resources))
	for _, group := range groups {
		for _, resource := range resources {
			if resource.Kind == group.kind {
				rows = append(rows, []string{group.title, resource.Title, resource.URL})
			}
		}
	}
	table(out, []column{{"Вид ресурса", 1920, false}, {"Наименование", 4355, false}, {"Адрес ресурса", 3080, false}}, rows)
}

func hourCells(hours rpd.Hours) []string {
	return []string{
		strconv.Itoa(hours.Lectures), strconv.Itoa(hours.Practice), strconv.Itoa(hours.Lab),
		strconv.Itoa(hours.Independent), strconv.Itoa(hours.Consultations),
		strconv.Itoa(hours.Attestation), strconv.Itoa(hours.Total),
	}
}

func optionalNumber(value int) string {
	if value <= 0 {
		return ""
	}
	return strconv.Itoa(value)
}

func joinLines(heading, detail string) string {
	if strings.TrimSpace(detail) == "" {
		return heading
	}
	return heading + "\n" + detail
}

func labeledText(out *strings.Builder, label, value string) {
	if strings.TrimSpace(value) != "" {
		paragraph(out, "Heading2", label)
		paragraph(out, "Normal", value)
	}
}

type column struct {
	title   string
	width   int
	numeric bool
}

func table(out *strings.Builder, columns []column, rows [][]string) {
	if len(rows) == 0 {
		return
	}
	width := 0
	for _, col := range columns {
		width += col.width
	}
	fmt.Fprintf(out, `<w:tbl><w:tblPr><w:tblW w:w="%d" w:type="dxa"/><w:tblBorders>`, width)
	for _, edge := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		fmt.Fprintf(out, `<w:%s w:val="single" w:sz="4" w:color="B9B9B9"/>`, edge)
	}
	out.WriteString(`</w:tblBorders><w:tblLayout w:type="fixed"/><w:tblCellMar><w:top w:w="50" w:type="dxa"/><w:left w:w="80" w:type="dxa"/><w:bottom w:w="50" w:type="dxa"/><w:right w:w="80" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
	for _, col := range columns {
		fmt.Fprintf(out, `<w:gridCol w:w="%d"/>`, col.width)
	}
	out.WriteString(`</w:tblGrid><w:tr><w:trPr><w:cantSplit/><w:tblHeader/></w:trPr>`)
	for _, col := range columns {
		writeCell(out, col, col.title, true)
	}
	out.WriteString("</w:tr>")
	for _, row := range rows {
		out.WriteString("<w:tr>")
		for i, col := range columns {
			writeCell(out, col, row[i], false)
		}
		out.WriteString("</w:tr>")
	}
	out.WriteString("</w:tbl>")
}

func writeCell(out *strings.Builder, col column, text string, header bool) {
	fmt.Fprintf(out, `<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, col.width)
	style := "TableText"
	if header {
		style = "TableHeader"
		out.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="EDEDED"/>`)
	} else if col.numeric {
		style = "TableNumber"
	}
	out.WriteString("</w:tcPr>")
	paragraph(out, style, text)
	out.WriteString("</w:tc>")
}

func paragraph(out *strings.Builder, style, text string) {
	out.WriteString(`<w:p><w:pPr><w:pStyle w:val="`)
	out.WriteString(style)
	out.WriteString(`"/></w:pPr><w:r>`)
	for i, line := range strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text), "\n") {
		if i != 0 {
			out.WriteString("<w:br/>")
		}
		for j, part := range strings.Split(line, "\t") {
			if j != 0 {
				out.WriteString("<w:tab/>")
			}
			out.WriteString(`<w:t xml:space="preserve">`)
			// EscapeText sanitizes XML characters and strings.Builder never fails a write.
			_ = xml.EscapeText(out, []byte(part))
			out.WriteString("</w:t>")
		}
	}
	out.WriteString("</w:r></w:p>")
}
