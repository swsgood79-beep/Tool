package main

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/xuri/excelize/v2"
	"image"
	"math"
	"strings"
	"time"
)

const machiningReferenceCaption = "대표 참고사진 — 실제 제품의 길이·가공 형상은 다를 수 있으며, 흑색은 최종 표면처리 기준입니다."

func machiningReportKind(part string) string {
	if strings.HasSuffix(strings.ToUpper(strings.TrimSpace(part)), "#B") {
		return "black"
	}
	return "plain"
}
func machiningReportLength(part string) string {
	parts := strings.FieldsFunc(part, func(r rune) bool { return r == '-' || r == '/' || r == '#' })
	found := []string{}
	for _, part := range parts {
		if strings.HasSuffix(strings.ToUpper(part), "L") {
			number := strings.TrimSuffix(strings.ToUpper(part), "L")
			valid := number != ""
			dots := 0
			for _, r := range number {
				if r == '.' {
					dots++
					if dots > 1 {
						valid = false
					}
				} else if r < '0' || r > '9' {
					valid = false
				}
			}
			if valid {
				found = append(found, number)
			}
		}
	}
	if len(found) == 1 {
		return found[0] + " mm"
	}
	return "길이 확인 필요"
}
func buildMachiningReport(j MachiningJob, photo []byte, now time.Time) ([]byte, error) {
	if machiningDone(j.Milling) < 1 {
		return nil, errors.New("가공 2차 완료 기록이 있어야 보고서를 저장할 수 있습니다")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(photo))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return nil, errors.New("대표 참고사진을 먼저 등록해 주세요")
	}
	f := excelize.NewFile()
	defer f.Close()
	sheet := "가공 완료 보고서"
	if err = f.SetSheetName("Sheet1", sheet); err != nil {
		return nil, err
	}
	var failure error
	check := func(e error) {
		if failure == nil && e != nil {
			failure = e
		}
	}
	style := func(fill, color string, size float64, bold bool) int {
		id, e := f.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "맑은 고딕", Size: size, Bold: bold, Color: color}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{fill}}, Alignment: &excelize.Alignment{Vertical: "center", WrapText: true}, Border: []excelize.Border{{Type: "left", Color: "CCD6E4", Style: 1}, {Type: "right", Color: "CCD6E4", Style: 1}, {Type: "top", Color: "CCD6E4", Style: 1}, {Type: "bottom", Color: "CCD6E4", Style: 1}}})
		check(e)
		return id
	}
	title := style("15365E", "FFFFFF", 22, true)
	label := style("EAF1FA", "163353", 10, true)
	body := style("FFFFFF", "162C46", 10, false)
	section := style("245A94", "FFFFFF", 11, true)
	muted := style("F3F6FA", "405573", 9, false)
	cell := func(pos, text string, st int) {
		check(f.SetCellStr(sheet, pos, text))
		check(f.SetCellStyle(sheet, pos, pos, st))
	}
	merge := func(start, end, text string, st int) {
		check(f.MergeCell(sheet, start, end))
		check(f.SetCellStr(sheet, start, text))
		check(f.SetCellStyle(sheet, start, end, st))
	}
	for i, width := range []float64{14, 22, 14, 24, 22, 22, 22, 22} {
		col, _ := excelize.ColumnNumberToName(i + 1)
		check(f.SetColWidth(sheet, col, col, width))
	}
	check(f.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: exportPtr(false)}))
	check(f.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: exportPtr(true)}))
	orientation := "landscape"
	check(f.SetPageLayout(sheet, &excelize.PageLayoutOptions{Size: exportPtr(9), Orientation: &orientation, FitToWidth: exportPtr(1), FitToHeight: exportPtr(0)}))
	check(f.SetPageMargins(sheet, &excelize.PageLayoutMarginsOptions{Left: exportPtr(.25), Right: exportPtr(.25), Top: exportPtr(.35), Bottom: exportPtr(.35)}))
	merge("A1", "H2", "가공 작업 완료 보고서", title)
	check(f.SetRowHeight(sheet, 1, 24))
	check(f.SetRowHeight(sheet, 2, 24))
	status := "부분 완료"
	if machiningDone(j.Milling) >= j.Required {
		status = "전량 완료"
	}
	if j.Test {
		status = "테스트 · " + status
	}
	merge("A3", "D3", status, label)
	kindLabel := "일반 베이스 대표사진"
	if machiningReportKind(j.Part) == "black" {
		kindLabel = "흑색(#B) 최종 표면처리 참고사진"
	}
	merge("E3", "H3", kindLabel, label)
	fields := []struct{ label, value string }{{"수주번호", j.Order}, {"프로젝트", j.Project}, {"발주번호", j.Purchase}, {"전체 품번", j.Part}, {"베이스 길이", machiningReportLength(j.Part)}, {"작업 수량", fmt.Sprintf("%d개", j.Required)}, {"완료 현황", status}, {"2차 누적 완료", fmt.Sprintf("%d개", machiningDone(j.Milling))}, {"남은 수량", fmt.Sprintf("%d개", max(0, j.Required-machiningDone(j.Milling)))}, {"사진 구분", kindLabel}}
	for i, field := range fields {
		row := i + 4
		cell(fmt.Sprintf("A%d", row), field.label, label)
		merge(fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row), field.value, body)
		check(f.SetRowHeight(sheet, row, 24))
		if i == 1 || i == 3 {
			check(f.SetRowHeight(sheet, row, 34))
		}
	}
	merge("E4", "H12", "", body)
	scale := math.Min(430/float64(cfg.Width), 215/float64(cfg.Height))
	check(f.AddPictureFromBytes(sheet, "E4", &excelize.Picture{Extension: ".jpg", File: photo, Format: &excelize.GraphicOptions{AltText: kindLabel + " · 대표 참고사진", Name: "BASEReference", OffsetX: 8, OffsetY: 6, ScaleX: scale, ScaleY: scale, LockAspectRatio: true, Positioning: "oneCell"}}))
	merge("E13", "H14", machiningReferenceCaption, muted)
	check(f.SetRowHeight(sheet, 14, 23))
	robots := []string{}
	for _, source := range j.Sources {
		seen := false
		for _, r := range robots {
			if r == source.Robot {
				seen = true
			}
		}
		if source.Robot != "" && !seen {
			robots = append(robots, source.Robot)
		}
	}
	merge("A15", "H15", "로봇품번: "+strings.Join(robots, " / "), body)
	check(f.SetRowHeight(sheet, 15, float64(max(24, ((len([]rune(strings.Join(robots, " / ")))+80)/90)*15))))
	merge("A17", "H17", "공정별 작업 기록", section)
	headers := []string{"공정", "상태", "수량", "작업자", "시작 일시", "완료 일시", "입고 확인 일시", "비고"}
	for i, v := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		cell(col+"18", v, label)
	}
	stamp := func(t *time.Time) string {
		if t == nil {
			return "—"
		}
		return t.In(kst).Format("2006.01.02 15:04:05")
	}
	row := 19
	for i, runs := range [][]MachiningRun{j.Cutting, j.MillingFirst, j.Milling} {
		phase := []string{"절단", "가공 1차", "가공 2차"}[i]
		if len(runs) == 0 {
			merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), phase+" · 기록 없음", body)
			row++
			continue
		}
		for _, run := range runs {
			state := "진행 중"
			qty := "입력 전"
			worker := run.StartedBy.Name
			if run.Completed != nil {
				state = "완료"
				qty = fmt.Sprint(run.Quantity)
				if run.CompletedBy != nil && run.CompletedBy.Name != worker {
					worker += " → " + run.CompletedBy.Name
				}
			} else if !run.QuantityOnComplete {
				qty = fmt.Sprint(run.Quantity)
			}
			note := ""
			if i == 2 && machiningLegacy(&j, run.ID) {
				note = "기존 가공 기록"
			}
			values := []string{phase, state, qty, worker, stamp(&run.Started), stamp(run.Completed), stamp(run.ReceiptAt), note}
			for c, v := range values {
				col, _ := excelize.ColumnNumberToName(c + 1)
				cell(fmt.Sprintf("%s%d", col, row), v, body)
			}
			check(f.SetRowHeight(sheet, row, 32))
			row++
		}
	}
	row++
	merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), fmt.Sprintf("공정 누적: 절단 %d개 / 가공 1차 %d개 / 가공 2차 %d개", machiningDone(j.Cutting), machiningFirstDone(&j), machiningDone(j.Milling)), label)
	row += 2
	if len(j.Corrections) > 0 {
		merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), "관리자 정정·취소 이력", section)
		row++
		for _, edit := range j.Corrections {
			action := "작업 취소"
			after := "취소"
			if edit.After != nil {
				action = "수량 정정"
				after = fmt.Sprintf("%d개", edit.After.Quantity)
			}
			phase := map[string]string{"cutting": "절단", "milling1": "가공 1차", "milling2": "가공 2차"}[edit.Phase]
			merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), fmt.Sprintf("%s · %s · 기존 %d개 → %s · %s · %s · 사유: %s", phase, action, edit.Before.Quantity, after, edit.Actor.Name, stamp(&edit.At), edit.Reason), body)
			check(f.SetRowHeight(sheet, row, 34))
			row++
			merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), "원래 시작: "+stamp(&edit.Before.Started)+" / 원래 완료: "+stamp(edit.Before.Completed), muted)
			row++
		}
		row++
	}
	merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), "대표 참고사진은 실제 완료 증빙사진이 아닙니다. 흑색 사진은 최종 표면처리 기준이며 현재 흑색 처리 완료를 뜻하지 않습니다.", muted)
	check(f.SetRowHeight(sheet, row, 28))
	row++
	merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), "문서 생성: "+now.In(kst).Format("2006.01.02 15:04:05")+"     담당 확인: __________________     관리 확인: __________________", muted)
	check(f.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("'%s'!$A$1:$H$%d", sheet, row), Scope: sheet}))
	if failure != nil {
		return nil, failure
	}
	data, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}
