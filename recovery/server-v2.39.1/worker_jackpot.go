package main

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

type jackpotPlayer struct {
	Name   string `json:"name"`
	Turn   int    `json:"turn"`
	Icons  [3]int `json:"icons"`
	Coins  int    `json:"coins"`
	Peak   int    `json:"peak"`
	Added  int    `json:"added"`
	Played string `json:"played"`
}
type jackpotStore struct{ mu sync.Mutex }

func jackpotPoints(i [3]int) int {
	switch {
	case i == [3]int{3, 3, 3}:
		return 500
	case i[0] == i[1] && i[1] == i[2]:
		return 4
	case i[0] == i[1] || i[1] == i[2] || i[0] == i[2]:
		return 1
	}
	return 0
}

// Each spin draws one of 10,000 equal tickets, then a uniform matching
// combination. The same tiers drive the worker's paytable.
type jackpotTier struct {
	Coins    int `json:"coins"`
	Tickets  int `json:"tickets"`
	patterns [][3]int
}

var jackpotTiers = func() []jackpotTier {
	tiers := []jackpotTier{{Coins: 500, Tickets: 1}, {Coins: 4, Tickets: 231}, {Coins: 1, Tickets: 4167}, {Coins: 0, Tickets: 5601}}
	for n := 0; n < 216; n++ {
		icons := [3]int{n / 36, n / 6 % 6, n % 6}
		for i := range tiers {
			if tiers[i].Coins == jackpotPoints(icons) {
				tiers[i].patterns = append(tiers[i].patterns, icons)
				break
			}
		}
	}
	return tiers
}()

func jackpotForTicket(ticket int) jackpotTier {
	for _, tier := range jackpotTiers {
		if ticket < tier.Tickets {
			return tier
		}
		ticket -= tier.Tickets
	}
	panic("invalid jackpot ticket")
}
func drawJackpot() ([3]int, error) {
	t, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return [3]int{}, err
	}
	tier := jackpotForTicket(int(t.Int64()))
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(tier.patterns))))
	if err != nil {
		return [3]int{}, err
	}
	return tier.patterns[n.Int64()], nil
}
func (g *jackpotPlayer) refill(today string) bool {
	if g.Coins != 0 || g.Played >= today {
		return false
	}
	g.Coins = 30
	if g.Peak < 30 {
		g.Peak = 30
	}
	g.Added = 0
	g.Icons = [3]int{0, 3, 1}
	g.Played = today
	return true
}
func (g *jackpotPlayer) spin(icons [3]int, today string) {
	g.Icons = icons
	g.Added = jackpotPoints(icons)
	g.Coins += g.Added - 1
	if g.Coins > g.Peak {
		g.Peak = g.Coins
	}
	g.Turn++
	g.Played = today
}

// Game state has its own lock and file. Never write business data or generate reports here.
func (a *App) jackpotHTTP(w http.ResponseWriter, r *http.Request) {
	get := r.Method == "GET"
	if !get {
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "게임 요청을 확인하세요.", 400)
			return
		}
	}
	a.mu.Lock()
	if a.machiningGate(w, r) || a.purchasingGate(w, r) {
		a.mu.Unlock()
		return
	}
	board := a.state.Board
	a.mu.Unlock()
	if !equal(r.Header.Get("X-Alpha-Board"), board) || board == "" {
		http.Error(w, "작업자 화면을 다시 열어 주세요.", 403)
		return
	}
	owner := communityIdentity(w, r, get)
	if owner == "" {
		http.Error(w, "쿠키를 허용하고 다시 열어 주세요.", 403)
		return
	}
	player := hashToken("alpha-jackpot:" + board + ":" + owner)
	a.jackpot.mu.Lock()
	defer a.jackpot.mu.Unlock()
	file := filepath.Join(a.dir, "jackpot-v1.json")
	players := map[string]jackpotPlayer{}
	b, err := os.ReadFile(file)
	if !os.IsNotExist(err) && (err != nil || json.Unmarshal(b, &players) != nil || players == nil) {
		http.Error(w, "게임 기록을 읽지 못했습니다.", 500)
		return
	}
	g, exists := players[player]
	today := day(time.Now())
	// A new visitor gets the preview without allocating a permanent row until first play.
	write := g.refill(today) && exists
	action := r.PostForm.Get("action")
	if !get {
		if !exists && len(players) >= 4096 {
			http.Error(w, "랭킹 저장 공간을 확인해 주세요.", 503)
			return
		}
		switch action {
		case "spin":
			turn, err := strconv.Atoi(r.PostForm.Get("turn"))
			if err != nil || turn < 1 || turn < g.Turn || turn > g.Turn+1 {
				http.Error(w, "다시 열어서 코인을 확인하세요.", 409)
				return
			}
			// A retry of the same turn never spends a second coin.
			if turn == g.Turn+1 {
				if g.Coins < 1 {
					http.Error(w, "내일 코인 30개가 지급됩니다.", 409)
					return
				}
				icons, err := drawJackpot()
				if err != nil {
					http.Error(w, "다시 시도하세요.", http.StatusServiceUnavailable)
					return
				}
				g.spin(icons, today)
				write = true
			}
		case "save":
			name := strings.TrimSpace(r.PostForm.Get("name"))
			if !utf8.ValidString(name) || !validText(name, 10) || strings.IndexFunc(name, func(c rune) bool { return !unicode.IsPrint(c) }) >= 0 {
				http.Error(w, "이름을 1~10자로 입력하세요.", 400)
				return
			}
			g.Name = name
			write = true
		default:
			http.Error(w, "지원하지 않는 요청입니다.", 400)
			return
		}
	}
	if write {
		players[player] = g
		b, err = json.Marshal(players)
		if err != nil || atomicFile(file, b) != nil {
			http.Error(w, "저장하지 못했습니다. 다시 시도하세요.", 500)
			return
		}
	}
	if !get && action == "spin" {
		jsonReply(w, g)
		return
	}
	type standing struct {
		Rank int    `json:"rank"`
		Name string `json:"name"`
		Peak int    `json:"peak"`
		Me   bool   `json:"me"`
	}
	ranks := []standing{}
	for key, p := range players {
		if p.Name != "" {
			ranks = append(ranks, standing{0, p.Name, p.Peak, key == player})
		}
	}
	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].Peak != ranks[j].Peak {
			return ranks[i].Peak > ranks[j].Peak
		}
		if ranks[i].Name != ranks[j].Name {
			return ranks[i].Name < ranks[j].Name
		}
		return ranks[i].Me && !ranks[j].Me
	})
	visible := []standing{}
	rank := 0
	for j, record := range ranks {
		if j == 0 || ranks[j-1].Peak != record.Peak {
			rank = j + 1
		}
		record.Rank = rank
		if j < 50 || record.Me {
			visible = append(visible, record)
		}
	}
	jsonReply(w, map[string]any{"game": g, "ranks": visible, "paytable": jackpotTiers})
}
