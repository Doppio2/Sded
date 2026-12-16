// Package exportdocx writes editable methodological guidelines as Word documents.
package exportdocx

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"diplom/internal/domain"
)

// Write packages the draft as a DOCX using its selected layout.
func Write(w io.Writer, draft domain.Draft) error {
	layout, ok := domain.LookupTemplate(draft.TemplateID)
	if !ok {
		return fmt.Errorf("неизвестный шаблон DOCX %q", draft.TemplateID)
	}
	title := domain.Title(draft)
	var body strings.Builder
	body.WriteString(xml.Header)
	body.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	if layout.Cover {
		for _, name := range []string{draft.University, draft.Faculty, draft.Department} {
			if strings.TrimSpace(name) != "" {
				paragraph(&body, "CoverInstitution", name)
			}
		}
		paragraph(&body, "CoverDiscipline", "По дисциплине «"+draft.Discipline+"»")
		paragraph(&body, "CoverTitle", title)
		paragraph(&body, "CoverTopic", draft.Topic)
		paragraph(&body, "PageTitle", draft.Topic)
	} else {
		paragraph(&body, "Title", title)
		paragraph(&body, "Topic", draft.Topic)
		metadata(&body, "Университет", draft.University)
		metadata(&body, "Факультет", draft.Faculty)
		metadata(&body, "Кафедра", draft.Department)
		metadata(&body, "Дисциплина", draft.Discipline)
	}

	metadata(&body, "Аудитория", draft.Audience)
	metadata(&body, "Уровень подготовки", draft.Level)
	if draft.Minutes > 0 {
		metadata(&body, "Продолжительность", strconv.Itoa(draft.Minutes)+" мин")
	}
	metadata(&body, "Условия выполнения", draft.Constraints)
	for _, section := range draft.Sections {
		visible, _ := domain.SectionRule(draft.TemplateID, section.ID)
		if !visible || strings.TrimSpace(section.Text) == "" {
			continue
		}
		paragraph(&body, "Heading1", section.Title)
		for _, line := range strings.Split(newlines(section.Text), "\n") {
			paragraph(&body, "Normal", line)
		}
	}
	body.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="850" w:bottom="1134" w:left="1701" w:header="567" w:footer="567" w:gutter="0"/></w:sectPr></w:body></w:document>`)

	packageWriter := zip.NewWriter(w)
	entries := []struct{ name, contents string }{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", packageRelationships},
		{"word/_rels/document.xml.rels", documentRelationships},
		{"word/document.xml", body.String()},
		{"word/styles.xml", styles},
	}
	for _, entry := range entries {
		part, err := packageWriter.Create(entry.name)
		if err != nil {
			return fmt.Errorf("создание части DOCX %s: %w", entry.name, err)
		}
		if _, err := io.WriteString(part, entry.contents); err != nil {
			return fmt.Errorf("запись части DOCX %s: %w", entry.name, err)
		}
	}
	return packageWriter.Close()
}

func metadata(out *strings.Builder, label, value string) {
	if strings.TrimSpace(value) != "" {
		paragraph(out, "Metadata", label+" — "+value)
	}
}

func newlines(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

func paragraph(out *strings.Builder, style, text string) {
	out.WriteString(`<w:p><w:pPr><w:pStyle w:val="`)
	out.WriteString(style)
	out.WriteString(`"/></w:pPr><w:r>`)
	for index, line := range strings.Split(newlines(text), "\n") {
		if index > 0 {
			out.WriteString("<w:br/>")
		}
		for column, fragment := range strings.Split(line, "\t") {
			if column > 0 {
				out.WriteString("<w:tab/>")
			}
			out.WriteString(`<w:t xml:space="preserve">`)
			// EscapeText replaces invalid XML characters. A strings.Builder write cannot fail.
			_ = xml.EscapeText(out, []byte(fragment))
			out.WriteString("</w:t>")
		}
	}
	out.WriteString("</w:r></w:p>")
}
