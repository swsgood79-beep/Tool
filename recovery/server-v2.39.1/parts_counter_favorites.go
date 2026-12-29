package main

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Dimensions are in mm. Store a single part OR a single bin, never a
// measurement, calculated quantity, calibration or account information.
type partsCounterFavorite struct {
	ID       string       `json:"id"`
	Revision int64        `json:"revision"`
	Name     string       `json:"name"`
	Part     *counterPart `json:"part,omitempty"`
	Bin      *counterBin  `json:"bin,omitempty"`
}

type counterPart struct {
	Shape string  `json:"shape"`
	D1    float64 `json:"d1"`
	D2    float64 `json:"d2"`
	D3    float64 `json:"d3"`
	D4    float64 `json:"d4"`
	Color string  `json:"color"`
}

type counterBin struct {
	WB        float64 `json:"wb"`
	LB        float64 `json:"lb"`
	WT        float64 `json:"wt"`
	LT        float64 `json:"lt"`
	H         float64 `json:"H"`
	IsTapered bool    `json:"isTapered"`
}

type counterFavoritesReply struct {
	Favorites []partsCounterFavorite `json:"favorites"`
	SavedID   string                 `json:"savedId,omitempty"`
}

var counterColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validCounterDimension(mm float64) bool {
	return mm >= 0.01 && mm <= 10000
}

func (p counterPart) valid() bool {
	if !counterColor.MatchString(p.Color) || !validCounterDimension(p.D1) || !validCounterDimension(p.D3) {
		return false
	}
	switch p.Shape {
	case "cylinder":
		return p.D2 >= 0 && p.D2 < p.D1 && p.D4 == 0
	case "box":
		return validCounterDimension(p.D2) && p.D4 >= 0 && 2*p.D4 < min(p.D1, p.D2)
	case "bolt":
		return validCounterDimension(p.D2) && p.D2 <= p.D1 && validCounterDimension(p.D4)
	case "nut":
		return validCounterDimension(p.D2) && p.D2 < p.D1 && p.D4 == 0
	}
	return false
}

func (f *partsCounterFavorite) parse(raw string) string {
	if len(raw) > 4096 || !utf8.ValidString(raw) {
		return "즐겨찾기 입력을 확인해 주세요."
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(f) != nil || dec.Decode(new(any)) != io.EOF || (f.Part == nil) == (f.Bin == nil) ||
		(f.ID == "") != (f.Revision == 0) || f.Revision < 0 {
		return "즐겨찾기 입력을 확인해 주세요."
	}
	f.Name = norm.NFC.String(strings.TrimSpace(f.Name))
	if !validText(f.Name, 80) || strings.IndexFunc(f.Name, unicode.IsControl) >= 0 {
		return "즐겨찾기 이름을 한 줄로 80자 이내로 입력해 주세요."
	}
	if f.Part != nil && !f.Part.valid() {
		return "부품 모양과 치수, 색상을 확인해 주세요."
	}
	if b := f.Bin; b != nil {
		if !b.IsTapered {
			b.WT, b.LT = b.WB, b.LB
		}
		if !validCounterDimension(b.WB) || !validCounterDimension(b.LB) ||
			!validCounterDimension(b.WT) || !validCounterDimension(b.LT) || !validCounterDimension(b.H) {
			return "부품함 안쪽 치수를 확인해 주세요."
		}
	}
	return ""
}

func counterFavoriteError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	jsonReply(w, map[string]string{"error": message})
}

// ServeHTTP holds a.mu through authorization, revision checks and durable commit.
func (a *App) counterFavoritesHTTP(w http.ResponseWriter, r *http.Request, path []string) {
	if len(path) == 3 {
		if a.state.Board == "" || !equal(path[1], a.state.Board) {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			counterFavoriteError(w, 405, "작업자는 즐겨찾기를 불러올 수만 있습니다.")
			return
		}
	} else {
		s, ok := a.admin(w, r)
		if !ok {
			return
		}
		if !managerAccount(&a.state, s) || s.MachiningDeviceID != "" {
			counterFavoriteError(w, 403, "관리자 권한이 필요합니다.")
			return
		}
		if r.Method == http.MethodPost && (s.CSRF == "" || !equal(r.PostFormValue("csrf"), s.CSRF)) {
			counterFavoriteError(w, 403, "관리자 요청 검증에 실패했습니다.")
			return
		}
	}
	var saved partsCounterFavorite
	if r.Method == http.MethodPost {
		if message := saved.parse(r.PostFormValue("favorite")); message != "" {
			counterFavoriteError(w, 400, message)
			return
		}
		index := -1
		for i, old := range a.state.PartsCounterFavorites {
			if (saved.Part == nil) != (old.Part == nil) {
				continue
			}
			if saved.ID == old.ID {
				if old.Revision == saved.Revision {
					index = i
				}
			} else if strings.EqualFold(old.Name, saved.Name) {
				counterFavoriteError(w, 409, "같은 이름의 즐겨찾기가 있습니다. 다른 이름을 입력하거나 기존 항목을 수정해 주세요.")
				return
			}
		}
		if saved.ID == "" {
			saved.ID = token()
		} else if index < 0 {
			counterFavoriteError(w, 409, "즐겨찾기가 변경되었습니다. 목록을 다시 불러온 뒤 수정해 주세요.")
			return
		}
		saved.Revision++
		err := a.commitWithoutInspectionReport(generalChange, func(s *State) error {
			if index < 0 {
				s.PartsCounterFavorites = append(s.PartsCounterFavorites, saved)
			} else {
				s.PartsCounterFavorites[index] = saved
			}
			return nil
		})
		if err != nil {
			counterFavoriteError(w, 500, "즐겨찾기를 저장하지 못했습니다. 서버 저장 상태를 확인해 주세요.")
			return
		}
	}
	items := a.state.PartsCounterFavorites
	if items == nil {
		items = []partsCounterFavorite{}
	}
	jsonReply(w, counterFavoritesReply{Favorites: items, SavedID: saved.ID})
}
