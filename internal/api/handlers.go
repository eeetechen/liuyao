package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"liuyao/internal/analyzer"
	"liuyao/internal/calendar"
	"liuyao/internal/liuyao"
	"liuyao/internal/quotes"
)

type CoinOption struct {
	Code       int      `json:"code"`       // 9, 8, 7, 6
	YaoName    string   `json:"yaoName"`    // 老阳, 少阴, 少阳, 老阴
	Pattern    string   `json:"pattern"`    // AAA, AAB, ABB, BBB
	Coins      []string `json:"coins"`      // ["A","A","A"]
	IsYang     bool     `json:"isYang"`
	IsMoving   bool     `json:"isMoving"`
	ShortDesc  string   `json:"shortDesc"`
}

type CoinMode struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	YangFace     string       `json:"yangFace"`
	YinFace      string       `json:"yinFace"`
	NoticeTip    string       `json:"noticeTip"`
	RuleTip      string       `json:"ruleTip"`
	Options      []CoinOption `json:"options"`
}

type LiuQinOption struct {
	Key        string   `json:"key"`
	Title      string   `json:"title"`
	Subtitle   string   `json:"subtitle"`
	References []string `json:"references"`
	MaleHint   string   `json:"maleHint,omitempty"`
	FemaleHint string   `json:"femaleHint,omitempty"`
}

type ConfigResponse struct {
	DailyQuote    quotes.Quote   `json:"dailyQuote"`
	ServerTime    string         `json:"serverTime"`
	Timezone      string         `json:"timezone"`
	CoinModes     []CoinMode     `json:"coinModes"`
	BaseNotices   []string       `json:"baseNotices"`
	LiuQinOptions []LiuQinOption `json:"liuQinOptions"`
}

func defaultCoinModes() []CoinMode {
	makeOpts := func(yang, yin string) []CoinOption {
		return []CoinOption{
			{
				Code:      9,
				YaoName:   "老阳",
				Pattern:   yang + yang + yang,
				Coins:     []string{yang, yang, yang},
				IsYang:    true,
				IsMoving:  true,
				ShortDesc: "三阳动爻 · 阳极变阴 ○",
			},
			{
				Code:      8,
				YaoName:   "少阴",
				Pattern:   yang + yang + yin,
				Coins:     []string{yang, yang, yin},
				IsYang:    false,
				IsMoving:  false,
				ShortDesc: "二阳一阴 · 静阴爻 ⚋",
			},
			{
				Code:      7,
				YaoName:   "少阳",
				Pattern:   yang + yin + yin,
				Coins:     []string{yang, yin, yin},
				IsYang:    true,
				IsMoving:  false,
				ShortDesc: "一阳二阴 · 静阳爻 ⚊",
			},
			{
				Code:      6,
				YaoName:   "老阴",
				Pattern:   yin + yin + yin,
				Coins:     []string{yin, yin, yin},
				IsYang:    false,
				IsMoving:  true,
				ShortDesc: "三阴动爻 · 阴极变阳 ×",
			},
		}
	}

	return []CoinMode{
		{
			ID:        "ab",
			Name:      "AB 面模式",
			YangFace:  "A",
			YinFace:   "B",
			NoticeTip: "准备三枚相同硬币或铜钱，自己约定 A 面（阳）与 B 面（阴），后续选爻按 AAA / AAB / ABB / BBB 对应录入",
			RuleTip:   "当前为 AB 面：A 代表阳面，B 代表阴面（不计顺序，看数量即可）",
			Options:   makeOpts("A", "B"),
		},
		{
			ID:        "yinyang",
			Name:      "阴阳面模式",
			YangFace:  "阳",
			YinFace:   "阴",
			NoticeTip: "准备三枚相同硬币或铜钱，提前分清阳面（背/图案）与阴面（字面），后续按 阳阳阳 / 阳阳阴 / 阳阴阴 / 阴阴阴 录入",
			RuleTip:   "当前为阴阳面：背/图案常定为阳，文字面常定为阴（不计顺序，看数量即可）",
			Options:   makeOpts("阳", "阴"),
		},
		{
			ID:        "flower_word",
			Name:      "硬币花字面",
			YangFace:  "花",
			YinFace:   "字",
			NoticeTip: "准备三枚一元或五角硬币，国徽/花卉图案面记为「花」，数字面额面记为「字」，后续按 花花花 / 花花字 / 花字字 / 字字字 录入",
			RuleTip:   "当前为硬币花字面：图案面为「花」（阳），面额数字面为「字」（阴）",
			Options:   makeOpts("花", "字"),
		},
		{
			ID:        "copper_manhan",
			Name:      "铜钱满汉面",
			YangFace:  "满",
			YinFace:   "汉",
			NoticeTip: "准备三枚乾隆通宝等仿古铜钱，背面满文记为「满」，正面汉字记为「汉」，后续按 满满满 / 满满汉 / 满汉汉 / 汉汉汉 录入",
			RuleTip:   "当前为铜钱满汉面：背面满文为「满」（阳），正面汉字为「汉」（阴）",
			Options:   makeOpts("满", "汉"),
		},
	}
}

func defaultBaseNotices() []string {
	return []string{
		"问题要具体、单一，一次只问一件事（例如「下月跳槽能否成功」，避免一次问多个方向）",
		"心静则卦灵：摇币前深呼吸静心 30 秒，脑中清晰默念所问之事",
		"无事不占、不动不占，同一件事短时间内切忌反复起卦试探",
		"摇币共六次，记录顺序严格「自下而上」：第一次为初爻，第六次为上爻",
		"若硬币滚落看不清或中途被打断，静心后可重新完整起卦，不必勉强凑数",
		"本工具仅作纯手动起卦记录与传统六爻辅助推演，不提供程序自动摇卦",
	}
}

func defaultLiuQinOptions() []LiuQinOption {
	return []LiuQinOption{
		{
			Key:        "妻财",
			Title:      "妻财",
			Subtitle:   "财运 · 投资 · 男测感情",
			References: []string{"工资奖金", "生意盈利", "投资理财", "催款讨债", "失物寻回", "男测恋爱/婚姻/配偶"},
			MaleHint:   "男生测感情、桃花、女朋友或妻子，优先选「妻财」",
		},
		{
			Key:        "官鬼",
			Title:      "官鬼",
			Subtitle:   "工作 · 事业 · 女测感情 · 隐患",
			References: []string{"求职面试", "升职加薪", "官司诉讼", "领导态度", "女测恋爱/婚姻/配偶", "疾病灾祸担忧"},
			FemaleHint: "女生测感情、桃花、男朋友或丈夫，优先选「官鬼」",
		},
		{
			Key:        "父母",
			Title:      "父母",
			Subtitle:   "考试 · 房产 · 合同 · 长辈",
			References: []string{"考试升学/成绩", "证书执照", "买房租房/车辆", "合同签约/offer", "父母长辈健康", "公司单位平台"},
		},
		{
			Key:        "子孙",
			Title:      "子孙",
			Subtitle:   "福气 · 医药 · 子女 · 创意",
			References: []string{"子女晚辈", "看病选药/康复", "化解忧虑是非", "副业灵感/客源", "宠物寻回", "旅行游玩是否开心"},
		},
		{
			Key:        "兄弟",
			Title:      "兄弟",
			Subtitle:   "朋友 · 同事 · 竞争 · 合伙",
			References: []string{"朋友/同学/手足", "同事关系", "商业竞争对手", "合伙人态度", "借钱/破财阻力"},
		},
	}
}

type DivineRequest struct {
	Lines    [6]int `json:"lines"` // bottom to top: 6,7,8,9
	Gender   string `json:"gender"`
	Question string `json:"question"`
}

type DivineResponse struct {
	Chart           *liuyao.DivinationChart `json:"chart"`
	Relations       []analyzer.RelationItem `json:"relations"`
	AskLiuQinPrompt string                  `json:"askLiuQinPrompt"`
}

type AnalyzeRequest struct {
	Lines        [6]int `json:"lines"`
	Timestamp    string `json:"timestamp"`
	Gender       string `json:"gender"`
	Question     string `json:"question"`
	TargetLiuQin string `json:"targetLiuQin"`
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/health", withCORS(handleHealth))
	mux.HandleFunc("/api/config", withCORS(handleConfig))
	mux.HandleFunc("/api/quote", withCORS(handleQuote))
	mux.HandleFunc("/api/divine", withCORS(handleDivine))
	mux.HandleFunc("/api/analyze", withCORS(handleAnalyze))
}

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	now := calendar.NowEastEight()
	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"timezone": "Asia/Shanghai (UTC+8)",
		"time":     now.Format(time.RFC3339),
	})
}

func handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	now := calendar.NowEastEight()
	writeJSON(w, http.StatusOK, ConfigResponse{
		DailyQuote:    quotes.DailyQuote(now),
		ServerTime:    now.Format("2006-01-02 15:04:05"),
		Timezone:      "UTC+8 (东八区)",
		CoinModes:     defaultCoinModes(),
		BaseNotices:   defaultBaseNotices(),
		LiuQinOptions: defaultLiuQinOptions(),
	})
}

func handleQuote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	current := r.URL.Query().Get("current")
	writeJSON(w, http.StatusOK, quotes.RandomQuote(current))
}

func handleDivine(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req DivineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数解析失败")
		return
	}
	var codes [6]liuyao.YaoCode
	for i, v := range req.Lines {
		if v < 6 || v > 9 {
			writeError(w, http.StatusBadRequest, "六爻数据不完整，请手动选满六个爻位（6/7/8/9）")
			return
		}
		codes[i] = liuyao.YaoCode(v)
	}
	gender := strings.TrimSpace(req.Gender)
	if gender != "男" && gender != "女" {
		writeError(w, http.StatusBadRequest, "请选择性别（男或女）")
		return
	}

	now := calendar.NowEastEight()
	dateInfo := calendar.ComputeDateInfo(now)
	chart, err := liuyao.Cast(codes, dateInfo, gender, strings.TrimSpace(req.Question))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	relations := analyzer.EnrichAndAnalyzeBase(chart)
	askPrompt := analyzer.BuildAskLiuQinPrompt(chart)

	writeJSON(w, http.StatusOK, DivineResponse{
		Chart:           chart,
		Relations:       relations,
		AskLiuQinPrompt: askPrompt,
	})
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数解析失败")
		return
	}
	var codes [6]liuyao.YaoCode
	for i, v := range req.Lines {
		if v < 6 || v > 9 {
			writeError(w, http.StatusBadRequest, "六爻数据无效")
			return
		}
		codes[i] = liuyao.YaoCode(v)
	}

	t := calendar.NowEastEight()
	if req.Timestamp != "" {
		if parsed, err := time.Parse(time.RFC3339, req.Timestamp); err == nil {
			t = parsed.In(calendar.EastEightLocation())
		}
	}

	dateInfo := calendar.ComputeDateInfo(t)
	gender := strings.TrimSpace(req.Gender)
	if gender == "" {
		gender = "男"
	}
	chart, err := liuyao.Cast(codes, dateInfo, gender, strings.TrimSpace(req.Question))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	relations := analyzer.EnrichAndAnalyzeBase(chart)
	result, err := analyzer.Analyze(chart, relations, strings.TrimSpace(req.TargetLiuQin))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
