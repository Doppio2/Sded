package exportdocx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"diplom/internal/domain"
)

func TestWriteProducesEditableWordDocument(t *testing.T) {
	for _, layout := range []string{domain.FormalTemplate, domain.CompactTemplate, domain.LabTemplate, domain.TaskTemplate} {
		t.Run(layout, func(t *testing.T) {
			draft := domain.Draft{
				TemplateID: layout,
				Topic:      "Сравнение: 2 < 4 & 4 > 2",
				University: "Учебный университет",
				Faculty:    "Факультет информационных технологий",
				Department: "Кафедра прикладной информатики",
				WorkNumber: "3.1",
				Discipline: "Основы программирования",
				Audience:   "Студенты второго курса",
				Minutes:    90,
				Sections: []domain.Section{
					{ID: "tasks", Title: "Задания", Text: "Проверить\r\nСравнить\tзначения\x00"},
				},
			}
			var encoded bytes.Buffer
			if err := Write(&encoded, draft); err != nil {
				t.Fatal(err)
			}
			archive, err := zip.NewReader(bytes.NewReader(encoded.Bytes()), int64(encoded.Len()))
			if err != nil {
				t.Fatal(err)
			}
			document := ""
			for _, entry := range archive.File {
				part, err := entry.Open()
				if err != nil {
					t.Fatal(err)
				}
				content, err := io.ReadAll(part)
				part.Close()
				if err != nil {
					t.Fatal(err)
				}
				decoder := xml.NewDecoder(bytes.NewReader(content))
				for {
					_, err := decoder.Token()
					if err == io.EOF {
						break
					}
					if err != nil {
						t.Fatalf("invalid XML in %s: %v", entry.Name, err)
					}
				}
				if entry.Name == "word/document.xml" {
					document = string(content)
				}
			}
			for _, want := range []string{
				"2 &lt; 4 &amp; 4 &gt; 2", "Задания", "Проверить</w:t></w:r></w:p>",
				"Сравнить</w:t><w:tab/>", "Основы программирования", "90 мин",
				draft.University, draft.Faculty, draft.Department, "№\u00a03.1",
			} {
				if !strings.Contains(document, want) {
					t.Errorf("document.xml is missing %q", want)
				}
			}
			hasCover := strings.Contains(document, `<w:pStyle w:val="CoverTitle"/>`)
			hasPageBreak := strings.Contains(document, `<w:pStyle w:val="PageTitle"/>`)
			if hasCover != (layout == "formal") || hasPageBreak != hasCover {
				t.Errorf("cover or page break does not match layout %s", layout)
			}
		})
	}
}
