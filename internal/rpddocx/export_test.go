package rpddocx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"diplom/internal/rpd"
)

func TestWriteProducesEditableCurriculumTables(t *testing.T) {
	program := rpd.Program{
		University: "Учебный университет",
		Discipline: "Структуры данных & алгоритмы",
		Direction:  "Информатика и вычислительная техника",
		Credits:    "2",
		City:       "Астрахань",
		Year:       2027,
		Competencies: []rpd.Competency{
			{Code: "ОПК-1", Indicator: "Выбирает структуру данных", Know: "Свойства списков", Can: "Выполнять поиск", Master: "Методами оценки"},
		},
		Topics: []rpd.Topic{
			{Semester: 1, Title: "Списки", Lectures: 6, Practice: 12, Independent: 18},
			{Semester: 2, Title: "Деревья", Lectures: 6, Lab: 12, Independent: 18},
		},
		Assessments: []rpd.Assessment{
			{Semester: 2, Kind: "intermediate", Form: "Зачёт", Criteria: "Решает задачу без ошибок"},
		},
		Resources: []rpd.Resource{
			{Kind: "primary", Title: "Справочник по алгоритмам"},
			{Kind: "electronic", Title: "Библиотека", URL: "https://example.test/?a=1&b=2"},
		},
	}
	var result bytes.Buffer
	if err := Write(&result, program); err != nil {
		t.Fatal(err)
	}
	docx, err := zip.NewReader(bytes.NewReader(result.Bytes()), int64(result.Len()))
	if err != nil {
		t.Fatal(err)
	}
	parts := make(map[string]string, len(docx.File))
	for _, file := range docx.File {
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		parser := xml.NewDecoder(bytes.NewReader(content))
		for {
			if _, err := parser.Token(); err != nil {
				if err != io.EOF {
					t.Fatalf("Invalid XML in %s: %v", file.Name, err)
				}
				break
			}
		}
		parts[file.Name] = string(content)
	}
	document := parts["word/document.xml"]
	const tables = 6
	if strings.Count(document, "<w:tbl>") != tables || strings.Count(document, "<w:tblHeader/>") != tables {
		t.Fatal("Expected editable Word tables with a repeatable header in each section")
	}
	for _, value := range []string{
		"Структуры данных &amp; алгоритмы", ">72</w:t>",
		"Промежуточная аттестация", "Справочник по алгоритмам", "?a=1&amp;b=2",
	} {
		if !strings.Contains(document, value) {
			t.Errorf("Missing value %q", value)
		}
	}
	if !strings.Contains(parts["word/footer1.xml"], `w:instr=" PAGE "`) {
		t.Fatal("Page number should use a native Word field")
	}
}
