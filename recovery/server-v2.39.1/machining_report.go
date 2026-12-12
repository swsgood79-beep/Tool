package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	xdraw "golang.org/x/image/draw"
)

const machiningReferenceCaption = "대표 참고사진 · 실제 완료 증빙사진이 아니며, 흑색은 최종 표면처리 예시입니다."

var machiningReportProcesses = [...]struct{ key, label string }{
	{"cutting", "절단"},
	{"milling1", "가공 1차"},
	{"milling2", "가공 2차"},
}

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
func buildMachiningReport(j MachiningJob, photo []byte, processPhoto func(string) []byte) ([]byte, error) {
	if machiningDone(j.Milling) < 1 {
		return nil, errors.New("가공 2차 완료 기록이 있어야 보고서를 저장할 수 있습니다")
	}
	f := excelize.NewFile()
	defer f.Close()
	sheet := "가공 완료 보고서"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return nil, err
	}
	var failure error
	check := func(e error) {
		if failure == nil && e != nil {
			failure = e
		}
	}
	style := func(fill, color string, size float64, bold bool, alignment string) int {
		id, e := f.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "맑은 고딕", Size: size, Bold: bold, Color: color}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{fill}}, Alignment: &excelize.Alignment{Vertical: "center", Horizontal: alignment, WrapText: true}, Border: []excelize.Border{{Type: "left", Color: "CCD6E4", Style: 1}, {Type: "right", Color: "CCD6E4", Style: 1}, {Type: "top", Color: "CCD6E4", Style: 1}, {Type: "bottom", Color: "CCD6E4", Style: 1}}})
		check(e)
		return id
	}
	title := style("15365E", "FFFFFF", 26, true, "center")
	label := style("DCEBFA", "163353", 13, true, "left")
	header := style("DCEBFA", "163353", 13, true, "center")
	body := style("FFFFFF", "162C46", 13, false, "left")
	section := style("245A94", "FFFFFF", 15, true, "center")
	muted := style("F3F6FA", "405573", 10, false, "left")
	runCell := style("FFFFFF", "162C46", 12, false, "center")
	secondRunCell := style("FCEBED", "512F36", 12, false, "center")
	secondQuantity := style("FCEBED", "8A2636", 16, true, "center")
	receiptCell := style("E3F4E8", "235641", 12, false, "center")
	photoPlaceholder := style("F3F6FA", "405573", 11, false, "center")
	summary := style("DCEBFA", "163353", 14, true, "center")
	cell := func(pos, text string, st int) {
		check(f.SetCellStr(sheet, pos, text))
		check(f.SetCellStyle(sheet, pos, pos, st))
	}
	merge := func(start, end, text string, st int) {
		check(f.MergeCell(sheet, start, end))
		check(f.SetCellStr(sheet, start, text))
		check(f.SetCellStyle(sheet, start, end, st))
	}
	widths := []float64{19, 17, 11, 23, 24, 23, 16, 8}
	for i, width := range widths {
		col, _ := excelize.ColumnNumberToName(i + 1)
		check(f.SetColWidth(sheet, col, col, width))
	}
	check(f.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: exportPtr(false)}))
	check(f.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: exportPtr(true)}))
	orientation := "portrait"
	check(f.SetPageLayout(sheet, &excelize.PageLayoutOptions{Size: exportPtr(9), Orientation: &orientation, FitToWidth: exportPtr(1), FitToHeight: exportPtr(1)}))
	check(f.SetPageMargins(sheet, &excelize.PageLayoutMarginsOptions{Left: exportPtr(.22), Right: exportPtr(.22), Top: exportPtr(.24), Bottom: exportPtr(.24), Header: exportPtr(0.0), Footer: exportPtr(0.0)}))
	merge("A1", "H2", "가공 작업 완료 보고서", title)
	status := "부분 완료"
	if machiningDone(j.Milling) >= j.Required {
		status = "전량 완료"
	}
	if j.Test {
		status = "테스트 · " + status
	}
	kindLabel := "일반 베이스 대표사진"
	if machiningReportKind(j.Part) == "black" {
		kindLabel = "흑색(#B) 최종 표면처리 참고사진"
	}
	merge("E3", "H3", kindLabel, section)
	robots := []string{}
	seenRobots := make(map[string]bool)
	for _, source := range j.Sources {
		robot := strings.TrimSpace(source.Robot)
		if robot != "" && !seenRobots[robot] {
			robots = append(robots, robot)
			seenRobots[robot] = true
		}
	}
	fields := []struct{ label, value string }{
		{"수주번호", j.Order},
		{"프로젝트", j.Project},
		{"발주번호", j.Purchase},
		{"로봇 품번", strings.Join(robots, "\n")},
		{"베이스 품번", j.Part},
		{"베이스 길이", machiningReportLength(j.Part)},
		{"작업 수량", fmt.Sprintf("%d개", j.Required)},
		{"완료 현황", status},
		{"남은 수량", fmt.Sprintf("%d개", max(0, j.Required-machiningDone(j.Milling)))},
		{"사진 구분", kindLabel},
	}
	stages := [][]MachiningRun{j.Cutting, j.MillingFirst, j.Milling}
	lines := 0
	for _, runs := range stages {
		lines += max(1, len(runs))
	}
	workHeight := 34.0
	if lines == 3 {
		workHeight = 44
	}
	for _, run := range j.Milling {
		if run.Completed != nil && run.ReceiptAt != nil {
			lines++
		}
	}

	const processPhotoHeight = 200.0
	// The title, headings, gaps, summary and footer use 236 points before scaling.
	nominalHeight := 236 + float64(lines)*workHeight + processPhotoHeight
	fieldHeights := make([]float64, len(fields))
	for i, field := range fields {
		fieldHeights[i] = machiningReportFieldHeight(field.value, int(widths[1]+widths[2]+widths[3])-7)
		if i == len(fields)-1 {
			fieldHeights[i] = max(30, fieldHeights[i])
		}
		nominalHeight += fieldHeights[i]
	}
	// Fit-to-page already scales down wider sheets. Stretch short reports
	// vertically before printing so the width-limited print fills the page.
	const printLayoutHeight = 1120.0
	heightScale := max(1, printLayoutHeight/nominalHeight)
	scaledHeight := func(height float64) float64 { return min(409, height*heightScale) }
	setHeight := func(row int, height float64) {
		check(f.SetRowHeight(sheet, row, scaledHeight(height)))
	}
	setHeight(1, 23)
	setHeight(2, 23)
	setHeight(3, 24)

	const firstFieldRow = 4
	lastFieldRow := firstFieldRow + len(fields) - 1
	for i, field := range fields {
		row := firstFieldRow + i
		cell(fmt.Sprintf("A%d", row), field.label, label)
		merge(fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row), field.value, body)
		setHeight(row, fieldHeights[i])
	}
	picture := func(data []byte, colWidths, rowHeights []float64, description string) (*excelize.Picture, error) {
		cropWidth, anchorWidth := 0, 0
		for _, width := range colWidths {
			cropWidth += int(math.Round(width * 7))
			anchorWidth += int(math.Round(width * 8))
		}
		points, anchorHeight := 0.0, 0
		for _, height := range rowHeights {
			height = scaledHeight(height)
			points += height
			// Match Excelize's row-to-anchor conversion for each individual row.
			anchorHeight += int(math.Ceil(height * 4 / 3.4))
		}
		cropHeight := int(math.Round(points * 4 / 3))
		fitted, err := machiningReportCoverPhoto(data, cropWidth, cropHeight)
		if err != nil {
			return nil, err
		}
		return &excelize.Picture{
			Extension: ".jpg", File: fitted,
			Format: &excelize.GraphicOptions{
				AltText:         description,
				ScaleX:          math.Nextafter(float64(anchorWidth)/float64(2*cropWidth), math.Inf(1)),
				ScaleY:          math.Nextafter(float64(anchorHeight)/float64(2*cropHeight), math.Inf(1)),
				LockAspectRatio: true, Positioning: "twoCell",
			},
		}, nil
	}
	merge("E4", fmt.Sprintf("H%d", lastFieldRow-1), "", body)
	basePhoto, err := picture(photo, widths[4:], fieldHeights[:len(fields)-1], kindLabel+" · 대표 참고사진")
	if err != nil {
		return nil, err
	}
	basePhoto.Format.Name = "BASEReference"
	check(f.AddPictureFromBytes(sheet, "E4", basePhoto))
	merge(fmt.Sprintf("E%d", lastFieldRow), fmt.Sprintf("H%d", lastFieldRow), machiningReferenceCaption, muted)
	setHeight(lastFieldRow+1, 5)
	photoRow := lastFieldRow + 2
	merge(fmt.Sprintf("A%d", photoRow), fmt.Sprintf("H%d", photoRow), "공정별 대표사진", section)
	setHeight(photoRow, 25)
	photoRow++
	groups := [][2]int{{1, 3}, {4, 5}, {6, 8}}
	bounds := func(group [2]int, r int) (string, string) {
		first, _ := excelize.CoordinatesToCellName(group[0], r)
		last, _ := excelize.CoordinatesToCellName(group[1], r)
		return first, last
	}
	for i, group := range groups {
		first, last := bounds(group, photoRow)
		merge(first, last, machiningReportProcesses[i].label, header)
	}
	setHeight(photoRow, 23)
	photoRow++
	setHeight(photoRow, processPhotoHeight)
	for i, group := range groups {
		first, last := bounds(group, photoRow)
		process := machiningReportProcesses[i]
		var fitted *excelize.Picture
		if processPhoto != nil {
			fitted, _ = picture(processPhoto(process.key), widths[group[0]-1:group[1]], []float64{processPhotoHeight}, process.label+" 대표사진")
		}
		if fitted == nil {
			merge(first, last, "설비 사진 미등록", photoPlaceholder)
			continue
		}
		merge(first, last, "", body)
		check(f.AddPictureFromBytes(sheet, first, fitted))
	}
	photoRow++
	merge(fmt.Sprintf("A%d", photoRow), fmt.Sprintf("H%d", photoRow), "공정 이해를 위한 참고사진입니다. 작업자와 설비에 따라 달라질 수 있습니다.", photoPlaceholder)
	setHeight(photoRow, 23)

	sectionRow := photoRow + 2
	headerRow := sectionRow + 1
	setHeight(photoRow+1, 8)
	setHeight(sectionRow, 25)
	setHeight(headerRow, 25)
	merge(fmt.Sprintf("A%d", sectionRow), fmt.Sprintf("H%d", sectionRow), "공정별 작업 기록", section)
	headers := []string{"공정", "상태", "수량", "작업자·확인자", "시작 일시", "완료 일시"}
	for i, v := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		cell(fmt.Sprintf("%s%d", col, headerRow), v, header)
	}
	merge(fmt.Sprintf("G%d", headerRow), fmt.Sprintf("H%d", headerRow), "비고", header)
	stamp := func(t *time.Time) string {
		if t == nil {
			return "—"
		}
		return t.In(kst).Format("2006.01.02\n15:04:05")
	}
	row := headerRow + 1
	for i, runs := range stages {
		phase := machiningReportProcesses[i].label
		if len(runs) == 0 {
			merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), phase+" · 기록 없음", body)
			setHeight(row, workHeight)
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
			values := []string{phase, state, qty, worker, stamp(&run.Started), stamp(run.Completed)}
			for c, v := range values {
				col, _ := excelize.ColumnNumberToName(c + 1)
				styleID := runCell
				if i == 2 && run.Completed != nil {
					styleID = secondRunCell
					if c == 2 {
						styleID = secondQuantity
					}
				}
				cell(fmt.Sprintf("%s%d", col, row), v, styleID)
			}
			noteStyle := runCell
			if i == 2 && run.Completed != nil {
				noteStyle = secondRunCell
			}
			merge(fmt.Sprintf("G%d", row), fmt.Sprintf("H%d", row), note, noteStyle)
			setHeight(row, workHeight)
			row++
		}
	}
	for _, run := range j.Milling {
		if run.Completed == nil || run.ReceiptAt == nil {
			continue
		}
		confirmer := "—"
		if run.ReceiptBy != nil && strings.TrimSpace(run.ReceiptBy.Name) != "" {
			confirmer = run.ReceiptBy.Name
		}
		values := []string{"ERP 입고 완료", "완료", fmt.Sprint(run.Quantity), confirmer, "—", stamp(run.ReceiptAt)}
		for c, v := range values {
			col, _ := excelize.ColumnNumberToName(c + 1)
			cell(fmt.Sprintf("%s%d", col, row), v, receiptCell)
		}
		merge(fmt.Sprintf("G%d", row), fmt.Sprintf("H%d", row), "", receiptCell)
		setHeight(row, workHeight)
		row++
	}
	setHeight(row, 5)
	row++
	merge(fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), fmt.Sprintf("공정 누적 · 절단 %d개 / 가공 1차 %d개 / 가공 2차 %d개", machiningDone(j.Cutting), machiningFirstDone(&j), machiningDone(j.Milling)), summary)
	setHeight(row, 27)
	check(f.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("'%s'!$A$1:$H$%d", sheet, row), Scope: sheet}))
	check(f.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", RefersTo: fmt.Sprintf("'%s'!$%d:$%d", sheet, sectionRow, headerRow), Scope: sheet}))
	if failure != nil {
		return nil, failure
	}
	data, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

func machiningReportFieldHeight(value string, lineWidth int) float64 {
	lines := 0
	for _, line := range strings.Split(value, "\n") {
		textWidth := 0
		lineCount := 1
		for _, word := range strings.Fields(line) {
			wordWidth := 0
			for _, r := range word {
				wordWidth++
				if r > 127 {
					wordWidth++
				}
			}
			if textWidth > 0 && textWidth+1+wordWidth > lineWidth {
				lineCount++
				textWidth = 0
			}
			if textWidth > 0 {
				textWidth++
			}
			textWidth += wordWidth
			for textWidth > lineWidth {
				lineCount++
				textWidth -= lineWidth
			}
		}
		lines += lineCount
	}
	return float64(min(409, max(22, lines*17+5)))
}

// Cover the photo cell without stretching the source or changing the saved
// reference photo. Render at twice the drawing resolution for printing.
func machiningReportCoverPhoto(data []byte, width, height int) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("대표 참고사진을 먼저 등록해 주세요")
	}
	crop := img.Bounds()
	w, h := crop.Dx(), crop.Dy()
	if w*height > h*width {
		inset := (w - max(1, h*width/height)) / 2
		crop.Min.X += inset
		crop.Max.X = crop.Min.X + max(1, h*width/height)
	} else {
		inset := (h - max(1, w*height/width)) / 2
		crop.Min.Y += inset
		crop.Max.Y = crop.Min.Y + max(1, w*height/width)
	}
	out := image.NewRGBA(image.Rect(0, 0, width*2, height*2))
	xdraw.CatmullRom.Scale(out, out.Bounds(), img, crop, xdraw.Src, nil)
	var buf bytes.Buffer
	err = jpeg.Encode(&buf, out, &jpeg.Options{Quality: 92})
	return buf.Bytes(), err
}
