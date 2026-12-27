package rpd

import (
	"strings"
	"testing"
)

func TestSampleMatchesStudyPlan(t *testing.T) {
	program := Sample()
	if fields := ExportErrors(program); len(fields) != 0 {
		t.Fatalf("sample cannot be exported: %v", fields)
	}
	total, semesters := Workload(program)
	if total.Total != 108 || total.Lectures != 16 || total.Practice != 16 || total.Lab != 26 ||
		total.Independent != 32 || total.Consultations != 1 || total.Attestation != 17 ||
		len(semesters) != 1 || semesters[0].Total != total.Total {
		t.Fatalf("unexpected workload: %+v, %+v", total, semesters)
	}

	program.PlannedHours++
	if message := ExportErrors(program)["topics"]; !strings.Contains(message, "108") || !strings.Contains(message, "109") {
		t.Fatalf("missing workload mismatch: %q", message)
	}
}

func TestWorkloadAcrossSemesters(t *testing.T) {
	program := Sample()
	program.Topics[0].Semester = 4
	total, semesters := Workload(program)
	if len(semesters) != 2 || semesters[0].Semester != 3 || semesters[1].Semester != 4 ||
		semesters[0].Total != 82 || semesters[1].Total != 26 || total.Total != 108 {
		t.Fatalf("unexpected semester totals: %+v", semesters)
	}
	program.Assessments[1].Semester = 5
	if ExportErrors(program)["assessments.1.semester"] == "" {
		t.Fatal("assessment outside the thematic plan was accepted")
	}
}

func TestExportDropsEmptyFormRowsWithoutEditingDraft(t *testing.T) {
	program := Sample()
	program.Topics = append(program.Topics, Topic{Semester: 1})
	program.Assessments = append(program.Assessments, Assessment{Semester: 1, Kind: "current"})
	exported := ForExport(program)
	if len(exported.Topics) != 4 || len(exported.Assessments) != 2 ||
		len(program.Topics) != 5 || len(program.Assessments) != 3 ||
		program.Topics[4].Semester != 1 || program.Assessments[2].Kind != "current" {
		t.Fatal("export cleanup did not preserve the saved form rows")
	}
}
