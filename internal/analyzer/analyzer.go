package analyzer

import (
	"fmt"
	"strings"
	"time"

	"liuyao/internal/calendar"
	"liuyao/internal/liuyao"
)

type RelationItem struct {
	Category      string `json:"category"` // 日月建 / 动变关系 / 三合局 / 六合六冲 / 三刑 / 空亡 / 墓库 / 伏神飞神 / 卦象属性
	Title         string `json:"title"`
	Impact        string `json:"impact"` // positive / negative / neutral / mixed
	InvolvedLines []int  `json:"involvedLines"`
	Summary       string `json:"summary"`
	Detail        string `json:"detail"`
}

type ActorVisualState struct {
	LinePos        int    `json:"linePos"` // 0 if FuShen without main match, else 1..6
	Label          string `json:"label"`
	SubLabel       string `json:"subLabel"`
	LiuQin         string `json:"liuQin"`
	Branch         string `json:"branch"`
	Element        string `json:"element"`
	IsFuShen       bool   `json:"isFuShen"`
	IsYingOverlap  bool   `json:"isYingOverlap"`
	Power          int    `json:"power"`          // 0..100
	Opacity        float64 `json:"opacity"`       // 0.25..1.0 (void translucency)
	TombState      string `json:"tombState"`      // none / trapped / peeking / broken
	BoundState     string `json:"boundState"`     // none / chained / freed
	HiddenState    string `json:"hiddenState"`    // none / buried / peeking / emerged
	Cracked        bool   `json:"cracked"`        // 月破/日破
	Charred        bool   `json:"charred"`        // 强火克焦黑
	Soaked         bool   `json:"soaked"`         // 强水克淋湿/淹没
	BuffLevel      int    `json:"buffLevel"`      // 0..3
	DamageLevel    int    `json:"damageLevel"`    // 0..3
	StatusTag      string `json:"statusTag"`      // 当前简短状态语
	SceneKey       string `json:"sceneKey"`       // 当前主五行实物化场景 key
}

type TimelineEvent struct {
	ID                string           `json:"id"`
	Act               string           `json:"act"`          // shi / target / finale
	Phase             string           `json:"phase"`        // assemble / month_day / moving_line / changed_line / sanhe / mediation / park / finale
	SourceType        string           `json:"sourceType"`   // row / month / day / line / changed / sanhe / system
	Title             string           `json:"title"`
	RoleBadge         string           `json:"roleBadge"`    // 世爻登场 / 用神登场 / 月建 / 日辰 / 原神 / 忌神 / 比扶 / 动变 / 三合局 / 通关 / 收束
	ReasonTitle       string           `json:"reasonTitle"`  // e.g. "为什么是原神？" / "为什么受日辰照耀？"
	ReasonDetail      string           `json:"reasonDetail"` // 详细生克/取用/原神忌神理由
	FlyingChars       []string         `json:"flyingChars,omitempty"`  // 从原表格飞出拆解变形的文字列表
	SourceLabel       string           `json:"sourceLabel"`
	SourceLinePos     int              `json:"sourceLinePos"`
	TargetActor       string           `json:"targetActor"` // shi / target / both / none
	Element           string           `json:"element"`     // 金 / 木 / 水 / 火 / 土
	Polarity          string           `json:"polarity"`    // positive / negative / neutral
	Intensity         string           `json:"intensity"`   // weak / medium / strong
	SceneKey          string           `json:"sceneKey"`    // e.g. sun_pos_strong, moon_pos_medium, water_pos_weak, fire_neg_strong
	SceneDesc         string           `json:"sceneDesc"`   // 实物化画面描述
	SpecialTransition string           `json:"specialTransition"`
	Narration         string           `json:"narration"`
	InactiveLines     []int            `json:"inactiveLines,omitempty"`
	ShiAfter          ActorVisualState `json:"shiAfter"`
	TargetAfter       ActorVisualState `json:"targetAfter"`
}

type YingQiItem struct {
	Branches       []string `json:"branches"`
	TimeHint       string   `json:"timeHint"`
	UpcomingDates  []string `json:"upcomingDates"`
	UpcomingMonths []string `json:"upcomingMonths"`
	RuleName       string   `json:"ruleName"`
	Reason         string   `json:"reason"`
	Priority       int      `json:"priority"`
}

type ReportSection struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Bullets []string `json:"bullets,omitempty"`
}

type VerdictInfo struct {
	Grade           string `json:"grade"` // 大吉 / 中吉 / 小吉 / 平 · 先难后易 / 小凶 / 大凶
	Tone            string `json:"tone"`  // auspicious / neutral / ominous
	Score           int    `json:"score"` // 0..100
	Headline        string `json:"headline"`
	ShiYingRelation string `json:"shiYingRelation"`
}

type AnalysisResult struct {
	TargetLiuQin      string           `json:"targetLiuQin"`
	TargetDescription string           `json:"targetDescription"`
	YongOnYing        bool             `json:"yongOnYing"`
	YongOnShi         bool             `json:"yongOnShi"`
	YingLineSummary   string           `json:"yingLineSummary"`
	InitialShi        ActorVisualState `json:"initialShi"`
	InitialTarget     ActorVisualState `json:"initialTarget"`
	FinalShi          ActorVisualState `json:"finalShi"`
	FinalTarget       ActorVisualState `json:"finalTarget"`
	ActiveLines       []int            `json:"activeLines"`
	InactiveLines     []int            `json:"inactiveLines"`
	Timeline          []TimelineEvent  `json:"timeline"`
	Verdict           VerdictInfo      `json:"verdict"`
	YingQiShort       string           `json:"yingQiShort"`
	YingQiDatesShort  string           `json:"yingQiDatesShort"`
	YingQiMonthsShort string           `json:"yingQiMonthsShort"`
	YingQiReasonShort string           `json:"yingQiReasonShort"`
	YingQiList        []YingQiItem     `json:"yingQiList"`
	ReportSections    []ReportSection  `json:"reportSections"`
	DeepSeekPrompt    string           `json:"deepSeekPrompt"`
}

// Branch relationship helpers (0=子,1=丑,2=寅,3=卯,4=辰,5=巳,6=午,7=未,8=申,9=酉,10=戌,11=亥)

func isClash(a, b int) bool {
	return (a-b+12)%12 == 6
}

func clashOf(b int) int {
	return (b + 6) % 12
}

var sixCombinePairs = map[int]int{
	0: 1, 1: 0, // 子丑
	2: 11, 11: 2, // 寅亥
	3: 10, 10: 3, // 卯戌
	4: 9, 9: 4, // 辰酉
	5: 8, 8: 5, // 巳申
	6: 7, 7: 6, // 午未
}

func isCombine(a, b int) bool {
	v, ok := sixCombinePairs[a]
	return ok && v == b
}

func combineOf(b int) int {
	return sixCombinePairs[b]
}

// Tomb branch for each element (增删卜易派：水土墓辰，木墓未，火墓戌，金墓丑)
func tombBranchOf(elem string) int {
	switch elem {
	case "木":
		return 7 // 未
	case "火":
		return 10 // 戌
	case "金":
		return 1 // 丑
	case "水", "土":
		return 4 // 辰
	}
	return -1
}

// Twelve life stages starting branch (长生位): 木亥(11), 火寅(2), 金巳(5), 水土申(8)
var twelveStageNames = [12]string{"长生", "沐浴", "冠带", "临官", "帝旺", "衰", "病", "死", "墓", "绝", "胎", "养"}

func twelveStageOf(elem string, branchIdx int) string {
	start := 8
	switch elem {
	case "木":
		start = 11
	case "火":
		start = 2
	case "金":
		start = 5
	case "水", "土":
		start = 8
	}
	offset := (branchIdx - start + 12) % 12
	return twelveStageNames[offset]
}

// 化进神 / 化退神 pairs
var advancePairs = map[[2]int]bool{
	{11, 0}: true, // 亥化子
	{2, 3}:  true, // 寅化卯
	{5, 6}:  true, // 巳化午
	{8, 9}:  true, // 申化酉
	{1, 4}:  true, // 丑化辰
	{4, 7}:  true, // 辰化未
	{7, 10}: true, // 未化戌
	{10, 1}: true, // 戌化丑
}

var retreatPairs = map[[2]int]bool{
	{0, 11}: true, // 子化亥
	{3, 2}:  true, // 卯化寅
	{6, 5}:  true, // 午化巳
	{9, 8}:  true, // 酉化申
	{4, 1}:  true, // 辰化丑
	{7, 4}:  true, // 未化辰
	{10, 7}: true, // 戌化未
	{1, 10}: true, // 丑化戌
}

func isBranchVoid(branchIdx int, xunKongIdx []int) bool {
	for _, k := range xunKongIdx {
		if k == branchIdx {
			return true
		}
	}
	return false
}

func strengthByMonth(monthElem, lineElem string) string {
	if monthElem == lineElem {
		return "旺"
	}
	if liuyao.ElementGenerates(monthElem, lineElem) {
		return "相"
	}
	if liuyao.ElementGenerates(lineElem, monthElem) {
		return "休"
	}
	if liuyao.ElementControls(lineElem, monthElem) {
		return "囚"
	}
	return "死"
}

func isStrongByMonth(s string) bool {
	return s == "旺" || s == "相"
}

type sanHeDef struct {
	Branches [3]int
	Mid      int
	Element  string
	Name     string
}

var sanHeDefs = []sanHeDef{
	{Branches: [3]int{8, 0, 4}, Mid: 0, Element: "水", Name: "申子辰三合水局"},
	{Branches: [3]int{2, 6, 10}, Mid: 6, Element: "火", Name: "寅午戌三合火局"},
	{Branches: [3]int{5, 9, 1}, Mid: 9, Element: "金", Name: "巳酉丑三合金局"},
	{Branches: [3]int{11, 3, 7}, Mid: 3, Element: "木", Name: "亥卯未三合木局"},
}

// EnrichAndAnalyzeBase enriches all YaoLines in place and extracts all base relations.
func EnrichAndAnalyzeBase(chart *liuyao.DivinationChart) []RelationItem {
	monthBr := chart.DateInfo.Month.BranchIdx
	monthElem := chart.DateInfo.Month.Element
	dayBr := chart.DateInfo.Day.BranchIdx
	dayElem := chart.DateInfo.Day.Element
	xk := chart.DateInfo.XunKongIdx

	var relations []RelationItem

	// Hexagram attributes
	for _, attr := range chart.MainHex.Attributes {
		switch attr {
		case "六冲卦":
			relations = append(relations, RelationItem{
				Category: "卦象属性",
				Title:    fmt.Sprintf("本卦「%s」为六冲卦", chart.MainHex.Name),
				Impact:   "mixed",
				Summary:  "内外六爻两两相冲，主事来得快、散得也快",
				Detail:   "六冲卦主变动急促、难以持久。测急事、脱身、解困、去病反为吉；测合作、长久感情、求稳守成则多生波折，需看用神是否旺相有合来化解。",
			})
		case "六合卦":
			relations = append(relations, RelationItem{
				Category: "卦象属性",
				Title:    fmt.Sprintf("本卦「%s」为六合卦", chart.MainHex.Name),
				Impact:   "positive",
				Summary:  "内外六爻两两相合，主和谐、缠绵、持久易成",
				Detail:   "六合卦利于合作、婚恋、长远谋划，事情容易达成共识；若测官司、甩脱麻烦、去病，则易拖延纠缠。",
			})
		case "游魂卦":
			relations = append(relations, RelationItem{
				Category: "卦象属性",
				Title:    fmt.Sprintf("本卦「%s」为游魂卦", chart.MainHex.Name),
				Impact:   "neutral",
				Summary:  "心神不定、出行变动或计划尚未落定之象",
				Detail:   "游魂卦常反映求测人内心犹豫、居无定所或事情正处在过渡变动期，利于外出拓展，不利死守原地。",
			})
		case "归魂卦":
			relations = append(relations, RelationItem{
				Category: "卦象属性",
				Title:    fmt.Sprintf("本卦「%s」为归魂卦", chart.MainHex.Name),
				Impact:   "neutral",
				Summary:  "回归本位、守成收束或难以远行之象",
				Detail:   "归魂卦主回归、安定、恋旧或受牵绊难以远走，测回家、找人、守业较为有利，测远行变动多有羁绊。",
			})
		}
	}
	if chart.ChangedHex != nil {
		for _, attr := range chart.ChangedHex.Attributes {
			if attr == "六冲卦" {
				relations = append(relations, RelationItem{
					Category: "卦象属性",
					Title:    fmt.Sprintf("变卦「%s」化六冲", chart.ChangedHex.Name),
					Impact:   "negative",
					Summary:  "事情发展到后期容易出现变数、散伙或突然转折",
					Detail:   "卦变六冲，若求长久之事多防先成后散；若测摆脱困境、解决纠纷，则有冲散阴霾之意。",
				})
			} else if attr == "六合卦" {
				relations = append(relations, RelationItem{
					Category: "卦象属性",
					Title:    fmt.Sprintf("变卦「%s」化六合", chart.ChangedHex.Name),
					Impact:   "positive",
					Summary:  "后期趋于融洽、达成协议或稳固收尾",
					Detail:   "卦变六合，说明事情经过变化后更容易走向和合稳定。",
				})
			}
		}
	}

	// Pass 1: Enrich each line with Month/Day/Void/Tomb/TwelveStage/Changed relations
	for i := range chart.Lines {
		line := &chart.Lines[i]
		line.StrengthLevel = strengthByMonth(monthElem, line.Element)
		line.TwelveStage = twelveStageOf(line.Element, dayBr)
		line.IsVoid = isBranchVoid(line.BranchIdx, xk)

		var badges []string

		// Month relationship
		if line.BranchIdx == monthBr {
			line.MonthRel = "临月建"
			badges = append(badges, "临月建")
		} else if isClash(monthBr, line.BranchIdx) {
			line.MonthRel = "月破"
			line.IsMonthBroken = true
			badges = append(badges, "月破")
		} else if isCombine(monthBr, line.BranchIdx) {
			line.MonthRel = "月合"
			badges = append(badges, "月合")
		} else if liuyao.ElementGenerates(monthElem, line.Element) {
			line.MonthRel = "月生"
		} else if monthElem == line.Element {
			line.MonthRel = "月扶"
		} else if liuyao.ElementControls(monthElem, line.Element) {
			line.MonthRel = "月克"
		} else if liuyao.ElementGenerates(line.Element, monthElem) {
			line.MonthRel = "月泄"
		} else {
			line.MonthRel = "月耗"
		}

		// Day relationship
		strongInMonth := isStrongByMonth(line.StrengthLevel) || line.MonthRel == "月合"
		if line.BranchIdx == dayBr {
			line.DayRel = "临日辰"
			badges = append(badges, "临日辰")
		} else if isClash(dayBr, line.BranchIdx) {
			if line.IsMoving {
				line.DayRel = "日冲"
				badges = append(badges, "日冲")
			} else if strongInMonth && !line.IsMonthBroken {
				line.DayRel = "日冲暗动"
				line.IsHiddenMove = true
				badges = append(badges, "暗动")
			} else {
				line.DayRel = "日破"
				line.IsDayBroken = true
				badges = append(badges, "日破")
			}
		} else if isCombine(dayBr, line.BranchIdx) {
			line.DayRel = "日合"
			badges = append(badges, "日合")
		} else if liuyao.ElementGenerates(dayElem, line.Element) {
			line.DayRel = "日生"
		} else if dayElem == line.Element {
			line.DayRel = "日扶"
		} else if liuyao.ElementControls(dayElem, line.Element) {
			line.DayRel = "日克"
		} else if liuyao.ElementGenerates(line.Element, dayElem) {
			line.DayRel = "日泄"
		} else {
			line.DayRel = "日耗"
		}

		// Tomb check (入日墓)
		if tombBranchOf(line.Element) == dayBr {
			line.InDayTomb = true
			badges = append(badges, "入日墓")
		}

		// Void classification (真空 / 假空)
		if line.IsVoid {
			hasSupport := strongInMonth || line.IsMoving || line.DayRel == "临日辰" || line.DayRel == "日生" || line.DayRel == "日扶" || line.DayRel == "日冲暗动"
			if hasSupport && !line.IsMonthBroken {
				line.VoidType = "假空"
				badges = append(badges, "旬空(假)")
			} else {
				line.VoidType = "真空"
				badges = append(badges, "旬空(真)")
			}
		}

		// Moving -> Changed relation
		if line.IsMoving && line.Changed != nil {
			ch := line.Changed
			var tags []string
			pair := [2]int{line.BranchIdx, ch.BranchIdx}

			if line.BranchIdx == ch.BranchIdx {
				tags = append(tags, "伏吟")
			}
			if advancePairs[pair] {
				tags = append(tags, "化进神")
			} else if retreatPairs[pair] {
				tags = append(tags, "化退神")
			}
			if liuyao.ElementGenerates(ch.Element, line.Element) {
				tags = append(tags, "回头生")
			} else if liuyao.ElementControls(ch.Element, line.Element) {
				tags = append(tags, "回头克")
			} else if ch.Element == line.Element && !advancePairs[pair] && !retreatPairs[pair] && line.BranchIdx != ch.BranchIdx {
				tags = append(tags, "化比和")
			} else if liuyao.ElementGenerates(line.Element, ch.Element) {
				tags = append(tags, "化泄")
			} else if liuyao.ElementControls(line.Element, ch.Element) {
				tags = append(tags, "化耗")
			}
			if isCombine(line.BranchIdx, ch.BranchIdx) {
				tags = append(tags, "化合")
			}
			if isClash(line.BranchIdx, ch.BranchIdx) {
				tags = append(tags, "化冲")
			}
			if isBranchVoid(ch.BranchIdx, xk) {
				tags = append(tags, "化空")
			}
			if tombBranchOf(line.Element) == ch.BranchIdx {
				tags = append(tags, "化墓")
			}
			if twelveStageOf(line.Element, ch.BranchIdx) == "绝" {
				tags = append(tags, "化绝")
			}

			ch.ChangeTags = tags
			if len(tags) > 0 {
				ch.ChangeRelation = strings.Join(tags, "·")
				badges = append(badges, tags[0])
			}
		}

		line.StatusBadges = badges
	}

	// Pass 2: Build readable base relations list for the panel below the table
	// 2.1 日月建重点作用
	for _, line := range chart.Lines {
		tag := lineShortTag(line)
		if line.IsMonthBroken {
			relations = append(relations, RelationItem{
				Category:      "日月建",
				Title:         fmt.Sprintf("%s 逢月破（%s月冲%s）", tag, chart.DateInfo.Month.Branch, line.Branch),
				Impact:        "negative",
				InvolvedLines: []int{line.Pos},
				Summary:       "当月受月建直冲，根基受损，短期难以发力",
				Detail:        fmt.Sprintf("%s被月建%s相冲为月破。若无日辰或动爻生扶合起，本月内力量大减；需待出月、或逢%s（填实）/%s（合破）之时方可缓和。", tag, chart.DateInfo.Month.Branch, line.Branch, calendar.Branches[combineOf(line.BranchIdx)]),
			})
		}
		if line.IsHiddenMove {
			relations = append(relations, RelationItem{
				Category:      "日月建",
				Title:         fmt.Sprintf("%s 得日冲暗动（%s日冲%s）", tag, chart.DateInfo.Day.Branch, line.Branch),
				Impact:        "positive",
				InvolvedLines: []int{line.Pos},
				Summary:       "静爻旺相逢日冲，暗中发动，效力等同明动",
				Detail:        fmt.Sprintf("%s在月建%s，本为静爻却被日辰%s冲起，属于「暗动」。它会主动去生克卦中其他爻，往往代表暗中发生的推动或急促变化。", tag, line.StrengthLevel, chart.DateInfo.Day.Branch),
			})
		} else if line.IsDayBroken {
			relations = append(relations, RelationItem{
				Category:      "日月建",
				Title:         fmt.Sprintf("%s 逢日破（%s日冲%s）", tag, chart.DateInfo.Day.Branch, line.Branch),
				Impact:        "negative",
				InvolvedLines: []int{line.Pos},
				Summary:       "休囚静爻逢日辰直冲，受挫散气",
				Detail:        fmt.Sprintf("%s在月令休囚无气，又遭日辰%s相冲，称为日破，短期难以发挥作用，容易事倍功半。", tag, chart.DateInfo.Day.Branch),
			})
		}
		if line.MonthRel == "临月建" || line.DayRel == "临日辰" {
			which := "临月建"
			if line.DayRel == "临日辰" {
				which = "临日辰"
			}
			if line.MonthRel == "临月建" && line.DayRel == "临日辰" {
				which = "并临日月建"
			}
			relations = append(relations, RelationItem{
				Category:      "日月建",
				Title:         fmt.Sprintf("%s %s（得令当权）", tag, which),
				Impact:        "positive",
				InvolvedLines: []int{line.Pos},
				Summary:       "与当日/当月地支相同，能量极强，百克不伤",
				Detail:        fmt.Sprintf("%s%s，处于当权旺势，自身底气十足，对他爻的生克作用力也会显著放大。", tag, which),
			})
		}
		if line.MonthRel == "月合" || line.DayRel == "日合" {
			which := line.MonthRel
			if line.DayRel == "日合" {
				which = line.DayRel
			}
			desc := "静爻逢合为合起（得生助），动爻逢合为合绊（行动暂被牵制，待冲开方发力）。"
			impact := "positive"
			if line.IsMoving {
				impact = "mixed"
			}
			relations = append(relations, RelationItem{
				Category:      "六合六冲",
				Title:         fmt.Sprintf("%s 逢%s", tag, which),
				Impact:        impact,
				InvolvedLines: []int{line.Pos},
				Summary:       fmt.Sprintf("%s与月/日成六合关系", tag),
				Detail:        desc,
			})
		}
	}

	// 2.2 空亡关系
	for _, line := range chart.Lines {
		if !line.IsVoid {
			continue
		}
		tag := lineShortTag(line)
		impact := "mixed"
		summary := "暂时力量虚浮，待出空或冲空填实后显效"
		detail := fmt.Sprintf("%s落于%s空亡（空%s%s）。目前属「%s」：", tag, chart.DateInfo.XunName, chart.DateInfo.XunKong[0], chart.DateInfo.XunKong[1], line.VoidType)
		if line.VoidType == "假空" {
			detail += "因自身得月令旺相或发动有生扶，并非真正无用，待出旬或逢冲空（" + calendar.Branches[clashOf(line.BranchIdx)] + "）/填实（" + line.Branch + "）之时便能落地成事。"
		} else {
			impact = "negative"
			summary = "休囚又逢空亡（偏真空），缺乏根基，短期难有实质产出"
			detail += "因休囚无气又逢空，若后续缺乏强旺动爻生扶或冲起，事情容易落空或虚有其表。"
		}
		relations = append(relations, RelationItem{
			Category:      "空亡",
			Title:         fmt.Sprintf("%s 逢旬空（%s）", tag, line.VoidType),
			Impact:        impact,
			InvolvedLines: []int{line.Pos},
			Summary:       summary,
			Detail:        detail,
		})
	}

	// 2.3 墓库关系（入日墓、入动墓、化墓）
	for _, line := range chart.Lines {
		tag := lineShortTag(line)
		if line.InDayTomb {
			relations = append(relations, RelationItem{
				Category:      "墓库",
				Title:         fmt.Sprintf("%s 入日墓（%s日为%s墓）", tag, chart.DateInfo.Day.Branch, line.Element),
				Impact:        "negative",
				InvolvedLines: []int{line.Pos},
				Summary:       "如同被收入仓库或关进房间，能量被暂时封锁压制",
				Detail:        fmt.Sprintf("%s属%s，墓库在%s，逢%s日为入日墓。若自身旺相称「入库」待冲开即可大用；若休囚称「入墓」主受困阻滞，需待%s（冲墓）之时打开局面。", tag, line.Element, calendar.Branches[dayBr], calendar.Branches[dayBr], calendar.Branches[clashOf(dayBr)]),
			})
		}
		if line.IsMoving && line.Changed != nil {
			for _, t := range line.Changed.ChangeTags {
				if t == "化墓" {
					relations = append(relations, RelationItem{
						Category:      "墓库",
						Title:         fmt.Sprintf("%s 动而化墓（化出%s）", tag, line.Changed.Branch),
						Impact:        "negative",
						InvolvedLines: []int{line.Pos},
						Summary:       "主动变化反而走进困局，施展不开手脚",
						Detail:        fmt.Sprintf("%s发动后化出%s，恰为自身%s五行的墓库，表示事情推进后易陷入停滞、纠结或被束缚，需逢%s冲开墓库。", tag, line.Changed.Branch, line.Element, calendar.Branches[clashOf(line.Changed.BranchIdx)]),
					})
				}
			}
		}
	}
	// 动爻作墓库（入动墓）
	for _, mover := range chart.Lines {
		if !mover.IsMoving && !mover.IsHiddenMove {
			continue
		}
		for _, other := range chart.Lines {
			if mover.Pos == other.Pos {
				continue
			}
			if tombBranchOf(other.Element) == mover.BranchIdx && (other.IsShi || other.IsYing || other.IsMoving) {
				relations = append(relations, RelationItem{
					Category:      "墓库",
					Title:         fmt.Sprintf("%s 入动爻%s之墓", lineShortTag(other), lineShortTag(mover)),
					Impact:        "negative",
					InvolvedLines: []int{mover.Pos, other.Pos},
					Summary:       "受动爻牵制收纳，暂时难以自由发挥",
					Detail:        fmt.Sprintf("动爻%s（%s）恰为%s（%s）的墓库，形成动墓羁绊，待冲开%s（逢%s）时解困。", lineShortTag(mover), mover.Branch, lineShortTag(other), other.Element, mover.Branch, calendar.Branches[clashOf(mover.BranchIdx)]),
				})
			}
		}
	}

	// 2.4 动变与动爻生克冲合关系
	for _, mover := range chart.Lines {
		if !mover.IsMoving && !mover.IsHiddenMove {
			continue
		}
		mTag := lineShortTag(mover)
		if mover.IsMoving && mover.Changed != nil && len(mover.Changed.ChangeTags) > 0 {
			ch := mover.Changed
			impact := "neutral"
			var notes []string
			for _, t := range ch.ChangeTags {
				switch t {
				case "回头生":
					impact = "positive"
					notes = append(notes, "变爻反过来生助本爻，源源不断补给能量，极强吉象")
				case "化进神":
					impact = "positive"
					notes = append(notes, "力量步步攀升、由小变大，事态越来越顺利")
				case "回头克":
					impact = "negative"
					notes = append(notes, "刚一发动就遭变爻反制克伤，最忌自毁长城，力量大打折扣")
				case "化退神":
					impact = "negative"
					notes = append(notes, "气势由强转弱、逐步消退，容易虎头蛇尾")
				case "化空":
					impact = "negative"
					notes = append(notes, "变化结果落入空亡，短期难见实效，需待出空")
				case "化绝":
					impact = "negative"
					notes = append(notes, "变入绝地，后劲不足、容易中断")
				case "化冲":
					impact = "negative"
					notes = append(notes, "本爻与变爻相冲（反吟之象），主反复折腾、进退摇摆")
				case "化合":
					impact = "mixed"
					notes = append(notes, "变爻拉住本爻成合，行动趋缓但关系更紧")
				case "伏吟":
					impact = "negative"
					notes = append(notes, "动而不变（伏吟），主心里焦急呻吟、原地踏步难突破")
				}
			}
			if len(notes) > 0 {
				relations = append(relations, RelationItem{
					Category:      "动变关系",
					Title:         fmt.Sprintf("%s 动变 %s%s（%s）", mTag, ch.Branch, ch.Element, strings.Join(ch.ChangeTags, "、")),
					Impact:        impact,
					InvolvedLines: []int{mover.Pos},
					Summary:       notes[0],
					Detail:        strings.Join(notes, "；") + "。",
				})
			}
		}

		// Moving line interacts with other lines
		for _, target := range chart.Lines {
			if target.Pos == mover.Pos {
				continue
			}
			tTag := lineShortTag(target)
			if isClash(mover.BranchIdx, target.BranchIdx) {
				relations = append(relations, RelationItem{
					Category:      "六合六冲",
					Title:         fmt.Sprintf("%s 冲 %s（%s%s相冲）", mTag, tTag, mover.Branch, target.Branch),
					Impact:        "mixed",
					InvolvedLines: []int{mover.Pos, target.Pos},
					Summary:       "动爻直冲目标爻，打破原有状态（冲空/冲墓可解困，冲散则受扰）",
					Detail:        fmt.Sprintf("%s发动冲撞%s。若%s原本空亡或入墓，此冲反而能将其冲醒冲开；若原本安稳，则会引发波动或冲突。", mTag, tTag, tTag),
				})
			} else if isCombine(mover.BranchIdx, target.BranchIdx) {
				relations = append(relations, RelationItem{
					Category:      "六合六冲",
					Title:         fmt.Sprintf("%s 合 %s（%s%s相合）", mTag, tTag, mover.Branch, target.Branch),
					Impact:        "positive",
					InvolvedLines: []int{mover.Pos, target.Pos},
					Summary:       "两爻相合牵连，主彼此吸引、合作或互相牵制",
					Detail:        fmt.Sprintf("%s发动与%s成六合，使两者产生紧密绑定；若是动爻克他爻却先被合住，则构成「贪合忘克」。", mTag, tTag),
				})
			} else if liuyao.ElementGenerates(mover.Element, target.Element) {
				relations = append(relations, RelationItem{
					Category:      "动变关系",
					Title:         fmt.Sprintf("%s 动生 %s（%s生%s）", mTag, tTag, mover.Element, target.Element),
					Impact:        "positive",
					InvolvedLines: []int{mover.Pos, target.Pos},
					Summary:       fmt.Sprintf("%s主动向%s输送能量，明显生扶增益", mTag, tTag),
					Detail:        fmt.Sprintf("%s发动以%s生%s，令%s气势增强。", mTag, mover.Element, target.Element, tTag),
				})
			} else if liuyao.ElementControls(mover.Element, target.Element) {
				relations = append(relations, RelationItem{
					Category:      "动变关系",
					Title:         fmt.Sprintf("%s 动克 %s（%s克%s）", mTag, tTag, mover.Element, target.Element),
					Impact:        "negative",
					InvolvedLines: []int{mover.Pos, target.Pos},
					Summary:       fmt.Sprintf("%s发动压制%s，造成阻力或消耗", mTag, tTag),
					Detail:        fmt.Sprintf("%s发动以%s克%s，对%s形成克制压力。", mTag, mover.Element, target.Element, tTag),
				})
			}
		}
	}

	// 2.5 三合局检测（动爻 + 暗动爻 + 变爻 + 月建 + 日辰）
	sanHeList := detectSanHe(chart)
	relations = append(relations, sanHeList...)

	// 2.6 三刑检测（动爻/暗动与卦爻/日月成刑）
	sanXingList := detectSanXing(chart)
	relations = append(relations, sanXingList...)

	// 2.7 伏神飞神关系
	for _, line := range chart.Lines {
		if line.FuShen == nil {
			continue
		}
		fu := line.FuShen
		impact := "neutral"
		if fu.FlyRel == "飞来生伏" || fu.FlyRel == "飞伏比和" {
			impact = "positive"
		} else if fu.FlyRel == "飞来克伏" || fu.FlyRel == "伏去生飞" {
			impact = "negative"
		}
		relations = append(relations, RelationItem{
			Category:      "伏神飞神",
			Title:         fmt.Sprintf("%s藏伏神 %s%s%s（%s）", line.PosName, fu.LiuQin, fu.Branch, fu.Element, fu.FlyRel),
			Impact:        impact,
			InvolvedLines: []int{line.Pos},
			Summary:       fmt.Sprintf("本卦缺%s，藏伏于%s%s%s之下", fu.LiuQin, line.LiuQin, line.Branch, line.Element),
			Detail:        fu.FlyRelDesc + "。",
		})
	}

	return relations
}

type sanHeMatch struct {
	Def      sanHeDef
	Complete bool
	Sources  []string
	Lines    []int
	Missing  string
}

func findSanHeMatches(chart *liuyao.DivinationChart) []sanHeMatch {
	branchSources := map[int][]string{}
	branchLines := map[int][]int{}
	add := func(br int, src string, linePos int) {
		branchSources[br] = append(branchSources[br], src)
		if linePos > 0 {
			branchLines[br] = append(branchLines[br], linePos)
		}
	}

	hasAnyActive := false
	for _, l := range chart.Lines {
		if l.IsMoving || l.IsHiddenMove {
			hasAnyActive = true
			add(l.BranchIdx, l.PosName+l.Branch+"动", l.Pos)
			if l.IsMoving && l.Changed != nil {
				add(l.Changed.BranchIdx, l.PosName+"变"+l.Changed.Branch, l.Pos)
			}
		}
	}
	if !hasAnyActive {
		return nil
	}
	// 日月建可补足一字成三合
	add(chart.DateInfo.Month.BranchIdx, "月建"+chart.DateInfo.Month.Branch, 0)
	add(chart.DateInfo.Day.BranchIdx, "日辰"+chart.DateInfo.Day.Branch, 0)

	var matches []sanHeMatch
	for _, def := range sanHeDefs {
		present := 0
		var srcs []string
		var lines []int
		lineSeen := map[int]bool{}
		missingBr := -1
		fromHexCount := 0

		for _, b := range def.Branches {
			if len(branchSources[b]) > 0 {
				present++
				srcs = append(srcs, branchSources[b][0])
				if len(branchLines[b]) > 0 {
					fromHexCount++
					for _, lp := range branchLines[b] {
						if !lineSeen[lp] {
							lineSeen[lp] = true
							lines = append(lines, lp)
						}
					}
				}
			} else {
				missingBr = b
			}
		}

		// Must involve at least 2 branches from active hexagram lines for complete, or 2 active lines including Mid for half-sanhe
		if present == 3 && fromHexCount >= 2 {
			matches = append(matches, sanHeMatch{
				Def:      def,
				Complete: true,
				Sources:  srcs,
				Lines:    lines,
			})
		} else if present == 2 && fromHexCount >= 2 && len(branchLines[def.Mid]) > 0 {
			matches = append(matches, sanHeMatch{
				Def:      def,
				Complete: false,
				Sources:  srcs,
				Lines:    lines,
				Missing:  calendar.Branches[missingBr],
			})
		}
	}
	return matches
}

func detectSanHe(chart *liuyao.DivinationChart) []RelationItem {
	matches := findSanHeMatches(chart)
	var out []RelationItem
	for _, m := range matches {
		if m.Complete {
			out = append(out, RelationItem{
				Category:      "三合局",
				Title:         fmt.Sprintf("成「%s」（%s）", m.Def.Name, strings.Join(m.Sources, " + ")),
				Impact:        "mixed",
				InvolvedLines: m.Lines,
				Summary:       fmt.Sprintf("三支聚合成强大%s局，合力远超单个动爻", m.Def.Element),
				Detail:        fmt.Sprintf("%s汇成%s，凝聚成一股极强的%s五行力量，会集中生扶或克制世爻与用神（具体吉凶看用神是否喜%s）。", strings.Join(m.Sources, "、"), m.Def.Name, m.Def.Element, m.Def.Element),
			})
		} else {
			out = append(out, RelationItem{
				Category:      "三合局",
				Title:         fmt.Sprintf("半合「%s」（待补%s）", m.Def.Name, m.Missing),
				Impact:        "neutral",
				InvolvedLines: m.Lines,
				Summary:       fmt.Sprintf("已有%s，待逢「%s」时补齐成完整%s局", strings.Join(m.Sources, " + "), m.Missing, m.Def.Element),
				Detail:        fmt.Sprintf("三合缺一（缺%s），目前呈蓄势待发之态，后市行至%s日或%s月补齐三合局时，往往是关键应期。", m.Missing, m.Missing, m.Missing),
			})
		}
	}
	return out
}

func detectSanXing(chart *liuyao.DivinationChart) []RelationItem {
	var out []RelationItem
	// Check 子卯无礼之刑 and 寅巳申 / 丑戌未 when at least one moving/hidden-moving line is involved
	present := map[int][]int{}
	hasActive := map[int]bool{}
	for _, l := range chart.Lines {
		if l.IsMoving || l.IsHiddenMove {
			present[l.BranchIdx] = append(present[l.BranchIdx], l.Pos)
			hasActive[l.BranchIdx] = true
		} else if l.IsShi || l.IsYing {
			present[l.BranchIdx] = append(present[l.BranchIdx], l.Pos)
		}
	}
	present[chart.DateInfo.Day.BranchIdx] = append(present[chart.DateInfo.Day.BranchIdx], 0)

	// 子卯相刑
	if len(present[0]) > 0 && len(present[3]) > 0 && (hasActive[0] || hasActive[3]) {
		lines := collectNonZero(present[0], present[3])
		out = append(out, RelationItem{
			Category:      "三刑",
			Title:         "子卯相刑（无礼之刑）",
			Impact:        "negative",
			InvolvedLines: lines,
			Summary:       "发动牵动子卯相刑，易有沟通不睦、细节摩擦或心里别扭",
			Detail:        "子水与卯木虽为相生，但同时构成相刑，表示看似帮忙或往来之中容易伴随不愉快、规则冲突或委屈。",
		})
	}
	// 寅巳申三刑
	if len(present[2]) > 0 && len(present[5]) > 0 && len(present[8]) > 0 && (hasActive[2] || hasActive[5] || hasActive[8]) {
		lines := collectNonZero(present[2], present[5], present[8])
		out = append(out, RelationItem{
			Category:      "三刑",
			Title:         "寅巳申三刑（恃势之刑）",
			Impact:        "negative",
			InvolvedLines: lines,
			Summary:       "三刑凑齐发动，防口舌是非、奔波磕碰或意外波折",
			Detail:        "寅巳申三支齐聚且有动爻牵动，做事须谨慎守规，防范突发冲突、手续卡壳或人际纠纷。",
		})
	}
	// 丑戌未三刑
	if len(present[1]) > 0 && len(present[10]) > 0 && len(present[7]) > 0 && (hasActive[1] || hasActive[10] || hasActive[7]) {
		lines := collectNonZero(present[1], present[10], present[7])
		out = append(out, RelationItem{
			Category:      "三刑",
			Title:         "丑戌未三刑（无恩之刑）",
			Impact:        "negative",
			InvolvedLines: lines,
			Summary:       "三土相刑，易因内部消耗、固执僵持而拖慢进度",
			Detail:        "丑戌未三刑发动，主事情推进易遇反复拉扯、互不退让，需主动破冰调和。",
		})
	}
	return out
}

func collectNonZero(slices ...[]int) []int {
	seen := map[int]bool{}
	var out []int
	for _, s := range slices {
		for _, v := range s {
			if v > 0 && !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	return out
}

func lineShortTag(l liuyao.YaoLine) string {
	role := ""
	if l.IsShi {
		role = "(世)"
	} else if l.IsYing {
		role = "(应)"
	}
	return fmt.Sprintf("%s%s%s%s", l.PosName, l.LiuQin, l.Branch, role)
}

// Element-specific tangible scene helper (金/木/水/火/土 × pos/neg × weak/medium/strong)
func describeElementScene(elem, polarity, intensity string) (string, string) {
	elCode := map[string]string{"水": "water", "火": "fire", "木": "wood", "金": "metal", "土": "earth"}[elem]
	polCode := "pos"
	if polarity == "negative" {
		polCode = "neg"
	}
	intCode := intensity
	if intCode == "" {
		intCode = "medium"
	}
	key := fmt.Sprintf("%s_%s_%s", elCode, polCode, intCode)

	descriptions := map[string]string{
		// 水
		"water_pos_weak":   "小人口干微疲，饮下一捧清露甘泉，顿时精神一振",
		"water_pos_medium": "脚边化出一条潺潺清溪蜿蜒流过，清润周身、元气回升",
		"water_pos_strong": "身周涌现波光粼粼的灵湖甘泉环绕托举，神采奕奕",
		"water_neg_weak":   "头顶飘来一小朵乌云淅沥淋雨，小人抱臂微缩沾湿衣襟",
		"water_neg_medium": "暴雨倾盆、积水漫过脚踝，小人顶雨踉跄抵挡",
		"water_neg_strong": "大浪洪水涌来将小人半淹没，冒着气泡吃力挣扎",
		// 火
		"fire_pos_weak":   "手中点亮一支温暖火把，驱散微寒、眼神发亮",
		"fire_pos_medium": "身旁燃起一团暖融融的篝火堆，烤火回血、暖意融融",
		"fire_pos_strong": "身后展开温暖壁炉与炽阳金轮，通体暖亮、活力满格",
		"fire_neg_weak":   "衣角突然窜出小火苗自燃，慌忙拍灭后略显灰头土脸",
		"fire_neg_medium": "火苗乱窜、浓烟滚滚，小人被熏得连连咳嗽后退",
		"fire_neg_strong": "烈焰轰然将小人燎了一遍，头发烧焦卷曲、满脸炭黑冒青烟",
		// 木
		"wood_pos_weak":   "脚边冒出几株嫩绿新芽，飘散点点生机微光提神",
		"wood_pos_medium": "身旁迅速抽枝长出繁茂翠竹与青树，绿荫庇护、生机勃发",
		"wood_pos_strong": "参天古木与繁花灵藤环绕盛开，小人沐浴青翠光环",
		"wood_neg_weak":   "地面窜出几根小藤蔓绊住脚踝，小人晃了晃用力挣脱",
		"wood_neg_medium": "带刺荆棘藤蔓缠住双臂与身躯，行动受阻、表情吃力",
		"wood_neg_strong": "巨型枯藤与落木倾压束缚，小人被困在荆棘丛中动弹不得",
		// 金
		"metal_pos_weak":   "手中凝出一面小巧青铜圆盾，稳住阵脚、防身护体",
		"metal_pos_medium": "身周浮现鎏金护甲片与剑影护持，气质锐利挺拔",
		"metal_pos_strong": "玄金全甲加身、飞剑环阵庇护，金光凛冽、威势大增",
		"metal_neg_weak":   "几道细小金属刃气擦过，衣袖划开小口、轻微擦伤",
		"metal_neg_medium": "寒光飞刃交错斩来，小人举臂格挡、护盾裂纹四起",
		"metal_neg_strong": "巨剑重斧携寒芒当头劈落，火花四溅，小人震退衣甲破损",
		// 土
		"earth_pos_weak":   "脚下凝出一块坚实青石板，小人站稳脚跟、心里踏实",
		"earth_pos_medium": "身周升起稳固厚土石台与矮墙，稳如泰山、安然无恙",
		"earth_pos_strong": "巍峨玄石山岳与八卦祭坛拔地而起托举小人，厚德载物",
		"earth_neg_weak":   "脚下地面微颤裂开细缝滚落碎石，小人晃了晃站不稳",
		"earth_neg_medium": "飞沙走石滚落砸来，小人抱头躲闪、满身尘土",
		"earth_neg_strong": "巨石压顶且脚陷流沙泥沼，小人沉重受压、寸步难行",
	}
	return key, descriptions[key]
}

var liuQinRefText = map[string]string{
	"父母": "学业考试、证书文书、房产车辆、合同协议、长辈父母、公司单位、庇护依靠",
	"兄弟": "朋友同事、合伙人、竞争对手、同辈手足、同行阻挠、花销破财",
	"官鬼": "工作事业、升职加薪、名声官位、官司纠纷、女测感情配偶、疾病隐患、领导权威",
	"妻财": "财运收入、投资理财、生意盈利、物品丢失、男测感情配偶、吃喝享乐",
	"子孙": "子女晚辈、开心解忧、医药疗愈、副业财源、宠物、自由创意、消灾化煞",
}

// Analyze performs full target-oriented Liu Yao analysis and generates the step-by-step animation timeline.
func Analyze(chart *liuyao.DivinationChart, relations []RelationItem, targetLiuQin string) (*AnalysisResult, error) {
	if _, ok := liuQinRefText[targetLiuQin]; !ok {
		return nil, fmt.Errorf("未知的六亲主事: %s", targetLiuQin)
	}

	shiLine := chart.Lines[chart.MainHex.ShiPos-1]
	yingLine := chart.Lines[chart.MainHex.YingPos-1]

	// Locate primary YongShen (用神)
	var targetLine *liuyao.YaoLine
	var targetFu *liuyao.FuShenInfo
	targetFuHostPos := 0

	bestScore := -1000
	for i := range chart.Lines {
		l := &chart.Lines[i]
		if l.LiuQin != targetLiuQin {
			continue
		}
		sc := 0
		if l.IsYing {
			sc += 40
		}
		if l.IsShi {
			sc += 35
		}
		if l.IsMoving || l.IsHiddenMove {
			sc += 30
		}
		if isStrongByMonth(l.StrengthLevel) {
			sc += 15
		}
		if l.MonthRel == "临月建" || l.DayRel == "临日辰" {
			sc += 20
		}
		if !l.IsVoid && !l.IsMonthBroken {
			sc += 10
		}
		sc += l.Pos // slight tie-breaker
		if sc > bestScore {
			bestScore = sc
			targetLine = l
		}
	}

	if targetLine == nil {
		// Search FuShen (伏神)
		for i := range chart.Lines {
			if chart.Lines[i].FuShen != nil && chart.Lines[i].FuShen.LiuQin == targetLiuQin {
				targetFu = chart.Lines[i].FuShen
				targetFuHostPos = chart.Lines[i].Pos
				break
			}
		}
	}

	yongOnYing := targetLine != nil && targetLine.IsYing
	yongOnShi := targetLine != nil && targetLine.IsShi

	// Build initial visual states for Shi and Target (用神/应爻)
	shiState := buildInitialActorState(shiLine, nil, 0, "世爻 · 求测人", false)
	var targetState ActorVisualState
	if targetLine != nil {
		label := fmt.Sprintf("用神 · %s", targetLiuQin)
		if yongOnYing {
			label = fmt.Sprintf("用神临应 · %s", targetLiuQin)
		} else if yongOnShi {
			label = fmt.Sprintf("用神持世 · %s", targetLiuQin)
		}
		targetState = buildInitialActorState(*targetLine, nil, 0, label, yongOnYing)
	} else if targetFu != nil {
		targetState = buildInitialActorState(chart.Lines[targetFuHostPos-1], targetFu, targetFuHostPos, fmt.Sprintf("伏神用神 · %s", targetLiuQin), targetFuHostPos == chart.MainHex.YingPos)
	} else {
		// Fallback to Ying line if somehow missing
		targetState = buildInitialActorState(yingLine, nil, 0, fmt.Sprintf("应爻 · %s", targetLiuQin), true)
	}

	initialShi := shiState
	initialTarget := targetState

	var timeline []TimelineEvent
	eventIdx := 0
	nextID := func() string {
		eventIdx++
		return fmt.Sprintf("evt_%02d", eventIdx)
	}

	activeLineSet := map[int]bool{
		shiLine.Pos: true,
	}
	if targetState.LinePos > 0 {
		activeLineSet[targetState.LinePos] = true
	}

	monthBr := chart.DateInfo.Month.BranchIdx
	monthElem := chart.DateInfo.Month.Element
	dayBr := chart.DateInfo.Day.BranchIdx
	dayElem := chart.DateInfo.Day.Element
	sanHeMatches := findSanHeMatches(chart)

	// Helper to run all influences for a single focused protagonist (first Act 1: shi, then Act 2: target)
	runActorAct := func(actName string, who string, actor *ActorVisualState, isFocusShi bool) {
		// 1. Assemble event: row flies from original table into center & chars split into figure
		var assembleChars []string
		var reasonTitle, reasonDetail, assembleTitle string
		if isFocusShi {
			assembleTitle = fmt.Sprintf("世爻代表自己（%s · %s%s%s）", shiLine.PosName, shiLine.LiuQin, shiLine.Branch, shiLine.Element)
			assembleChars = splitRunes(fmt.Sprintf("%s%s%s%s世", shiLine.PosName, shiLine.LiuQin, shiLine.Branch, shiLine.Element))
			reasonTitle = "世爻代表自己"
			reasonDetail = fmt.Sprintf("六爻以世爻代表求测人自身。本卦属%s「%s卦」，世落%s（%s%s%s），月令处于「%s」态，初始状态为「%s」。先看自身底气，再看外力生克。",
				chart.MainHex.PalaceName, chart.MainHex.Generation, shiLine.PosName, shiLine.LiuQin, shiLine.Branch, shiLine.Element, shiLine.StrengthLevel, actor.StatusTag)
		} else {
			if yongOnYing {
				assembleTitle = fmt.Sprintf("应爻即主事「%s」（%s · %s%s）", targetLiuQin, yingLine.PosName, actor.Branch, actor.Element)
			} else if actor.IsFuShen {
				assembleTitle = fmt.Sprintf("主事「%s」为伏神（伏于%s下 · %s%s）", targetLiuQin, chart.Lines[actor.LinePos-1].PosName, actor.Branch, actor.Element)
			} else {
				assembleTitle = fmt.Sprintf("主事「%s」与应爻定位（%s）", targetLiuQin, actor.SubLabel)
			}
			assembleChars = splitRunes(fmt.Sprintf("%s%s%s%s", targetLiuQin, actor.Branch, actor.Element, map[bool]string{true: "应", false: "用"}[yongOnYing]))
			reasonTitle = fmt.Sprintf("主事「%s」与应爻定位", targetLiuQin)
			if yongOnShi {
				reasonDetail = fmt.Sprintf("你选择「%s」主事，此六亲正好落在世爻（用神持世），代表事情与你一体相连。同时参考应爻%s（%s%s%s）的环境呼应。", targetLiuQin, yingLine.PosName, yingLine.LiuQin, yingLine.Branch, yingLine.Element)
			} else if yongOnYing {
				reasonDetail = fmt.Sprintf("你选择「%s」主事，正好与应爻重合（用神临应，落%s·%s%s），既代表所问之事本身也代表对方/环境，是全卦最核心的落脚点。", targetLiuQin, yingLine.PosName, actor.Branch, actor.Element)
			} else if actor.IsFuShen {
				reasonDetail = fmt.Sprintf("本卦明面上未见「%s」，故从本宫首卦寻出伏神「%s%s%s」（藏于%s之下），同时联动应爻%s观察外部走势。", targetLiuQin, targetLiuQin, actor.Branch, actor.Element, chart.Lines[actor.LinePos-1].PosName, yingLine.PosName)
			} else {
				reasonDetail = fmt.Sprintf("你选择「%s」主事，在卦中定位%s（%s%s），代表所问之事的核心落点；同时联动应爻（%s·%s%s）观察外在条件。", targetLiuQin, actor.SubLabel, actor.Branch, actor.Element, yingLine.PosName, yingLine.LiuQin, yingLine.Branch)
			}
		}

		timeline = append(timeline, TimelineEvent{
			ID:            nextID(),
			Act:           actName,
			Phase:         "assemble",
			SourceType:    "row",
			Title:         assembleTitle,
			RoleBadge:     map[bool]string{true: "世爻 · 自身", false: "用神 · 主事"}[isFocusShi],
			ReasonTitle:   reasonTitle,
			ReasonDetail:  reasonDetail,
			FlyingChars:   assembleChars,
			SourceLabel:   actor.SubLabel,
			SourceLinePos: actor.LinePos,
			TargetActor:   who,
			Element:       actor.Element,
			Polarity:      "neutral",
			Intensity:     "medium",
			SceneKey:      "assemble_" + who,
			SceneDesc:     map[bool]string{true: "定位世爻，检视自身根基与状态", false: fmt.Sprintf("定位主事「%s」与应爻状态", targetLiuQin)}[isFocusShi],
			Narration:     reasonDetail,
			ShiAfter:      shiState,
			TargetAfter:   targetState,
		})

		// 2. Month Jian (化明月照耀/寒月施压)
		if ev := applySingleCosmic(nextID, actName, who, "month", "月建", chart.DateInfo.Month.GanZhi, chart.DateInfo.Month.Branch, monthBr, monthElem, actor, &shiState, &targetState); ev != nil {
			timeline = append(timeline, *ev)
		}

		// 3. Day Chen (化太阳照耀/烈日炙烤)
		if ev := applySingleCosmic(nextID, actName, who, "day", "日辰", chart.DateInfo.Day.GanZhi, chart.DateInfo.Day.Branch, dayBr, dayElem, actor, &shiState, &targetState); ev != nil {
			timeline = append(timeline, *ev)
		}

		// 4. Find mediation yuanShen for this actor
		actorYuanShenPos := 0
		for _, l := range chart.Lines {
			if (l.IsMoving || l.IsHiddenMove) && l.Pos != actor.LinePos && liuyao.ElementGenerates(l.Element, actor.Element) {
				actorYuanShenPos = l.Pos
				break
			}
		}

		// 5. Moving / Hidden-Moving lines acting on this actor
		for _, mover := range chart.Lines {
			if !mover.IsMoving && !mover.IsHiddenMove {
				continue
			}
			activeLineSet[mover.Pos] = true

			// Self changed line (回头生/克/进/退/墓/绝)
			if mover.IsMoving && mover.Changed != nil && mover.Pos == actor.LinePos {
				ch := mover.Changed
				pol, inten, rTitle, rDetail, trans := evaluateChangedDetailed(mover, ch, actor.Label)
				if pol != "neutral" || trans != "" {
					sceneKey, sceneDesc := describeElementScene(ch.Element, pol, inten)
					applyEffectToActor(actor, ch.Element, pol, inten, trans, sceneKey)
					badge := "动变助力"
					if pol == "negative" {
						badge = "回头反制"
					}
					timeline = append(timeline, TimelineEvent{
						ID:                nextID(),
						Act:               actName,
						Phase:             "changed_line",
						SourceType:        "changed",
						Title:             fmt.Sprintf("%s动化%s%s（%s）", mover.PosName, ch.Branch, ch.Element, ch.ChangeRelation),
						RoleBadge:         badge,
						ReasonTitle:       rTitle,
						ReasonDetail:      rDetail,
						FlyingChars:       splitRunes(fmt.Sprintf("变%s%s%s", ch.LiuQin, ch.Branch, ch.Element)),
						SourceLabel:       fmt.Sprintf("变爻 · %s%s", ch.Branch, ch.Element),
						SourceLinePos:     mover.Pos,
						TargetActor:       who,
						Element:           ch.Element,
						Polarity:          pol,
						Intensity:         inten,
						SceneKey:          sceneKey,
						SceneDesc:         sceneDesc,
						SpecialTransition: trans,
						Narration:         rDetail + " " + transitionExplain(trans),
						ShiAfter:          shiState,
						TargetAfter:       targetState,
					})
				}
			}

			// Other moving line acting on this actor
			if mover.Pos != actor.LinePos {
				if ev := applyMoverDetailed(nextID, actName, mover, actor, who, &shiState, &targetState, chart, actorYuanShenPos); ev != nil {
					timeline = append(timeline, *ev)
				}
			}
		}

		// 6. SanHe Bureau acting on this actor
		for _, m := range sanHeMatches {
			if !m.Complete {
				continue
			}
			for _, lp := range m.Lines {
				activeLineSet[lp] = true
			}
			elem := m.Def.Element
			pol := ""
			roleBadge := "三合局"
			rTitle := ""
			rDetail := ""
			if liuyao.ElementGenerates(elem, actor.Element) {
				pol = "positive"
				roleBadge = "三合原神局"
				rTitle = fmt.Sprintf("为什么%s是超级原神？", m.Def.Name)
				rDetail = fmt.Sprintf("%s汇合成完整%s局，%s生%s，把三股力量拧成一股强力生扶%s，威力远超单个动爻！", strings.Join(m.Sources, "、"), elem, elem, actor.Element, actor.Label)
			} else if elem == actor.Element {
				pol = "positive"
				roleBadge = "三合比扶局"
				rTitle = fmt.Sprintf("为什么%s能强力帮扶？", m.Def.Name)
				rDetail = fmt.Sprintf("%s合成%s局，与%s同属%s五行，形成庞大同类气场帮扶壮势！", strings.Join(m.Sources, "、"), elem, actor.Label, elem)
			} else if liuyao.ElementControls(elem, actor.Element) {
				pol = "negative"
				roleBadge = "三合忌神局"
				rTitle = fmt.Sprintf("为什么%s构成强力忌神？", m.Def.Name)
				rDetail = fmt.Sprintf("%s合成%s局，%s克%s，克制目标者为忌神，三支合力来克压力极大！", strings.Join(m.Sources, "、"), elem, elem, actor.Element)
			}
			if pol == "" {
				continue
			}
			trans := computeSpecialTransition(actor, pol, "strong", false)
			sceneKey, sceneDesc := describeElementScene(elem, pol, "strong")
			applyEffectToActor(actor, elem, pol, "strong", trans, sceneKey)
			timeline = append(timeline, TimelineEvent{
				ID:                nextID(),
				Act:               actName,
				Phase:             "sanhe",
				SourceType:        "sanhe",
				Title:             fmt.Sprintf("%s成局作用于%s", m.Def.Name, actor.Label),
				RoleBadge:         roleBadge,
				ReasonTitle:       rTitle,
				ReasonDetail:      rDetail,
				FlyingChars:       splitRunes(m.Def.Name),
				SourceLabel:       m.Def.Name,
				TargetActor:       who,
				Element:           elem,
				Polarity:          pol,
				Intensity:         "strong",
				SceneKey:          sceneKey,
				SceneDesc:         sceneDesc,
				SpecialTransition: trans,
				Narration:         rDetail + " " + transitionExplain(trans),
				ShiAfter:          shiState,
				TargetAfter:       targetState,
			})
		}

		// 7. Park this protagonist to the side
		parkTitle := "世爻状态小结"
		parkNarr := fmt.Sprintf("世爻（代表自己）综合评估为「%s」（气势 %d/100），接下来推演主事「%s」与应爻。", actor.StatusTag, actor.Power, targetLiuQin)
		if !isFocusShi {
			parkTitle = fmt.Sprintf("主事「%s」状态小结", targetLiuQin)
			parkNarr = fmt.Sprintf("主事「%s」综合评估为「%s」（气势 %d/100），接下来综合世应与用神定吉凶与应期。", targetLiuQin, actor.StatusTag, actor.Power)
		}
		timeline = append(timeline, TimelineEvent{
			ID:           nextID(),
			Act:          actName,
			Phase:        "park",
			SourceType:   "system",
			Title:        parkTitle,
			RoleBadge:    "阶段定格",
			ReasonTitle:  "本阶段小结",
			ReasonDetail: parkNarr,
			SourceLabel:  actor.Label,
			TargetActor:  who,
			Element:      actor.Element,
			Polarity:     "neutral",
			Intensity:    "weak",
			SceneKey:     "park_" + who,
			SceneDesc:    parkTitle,
			Narration:    parkNarr,
			ShiAfter:     shiState,
			TargetAfter:  targetState,
		})
	}

	// Execute Act 1 (Shi) then Act 2 (Target / Ying)
	runActorAct("shi", "shi", &shiState, true)
	if !yongOnShi {
		runActorAct("target", "target", &targetState, false)
	} else {
		// Copy Shi final state onto Target when YongShen holds Shi, and still run a concise Ying/Target confirmation
		targetState = shiState
		targetState.Label = fmt.Sprintf("用神持世 · %s", targetLiuQin)
		timeline = append(timeline, TimelineEvent{
			ID:           nextID(),
			Act:          "target",
			Phase:        "assemble",
			SourceType:   "row",
			Title:        fmt.Sprintf("用神「%s」持世，与世爻一体同心", targetLiuQin),
			RoleBadge:    "用神持世",
			ReasonTitle:  "为什么不用单独另取一爻？",
			ReasonDetail: fmt.Sprintf("你选的「%s」恰好就在世爻上（用神持世），代表事来就我；同时应爻（%s·%s%s%s）作为外部呼应呈现在右侧。", targetLiuQin, yingLine.PosName, yingLine.LiuQin, yingLine.Branch, yingLine.Element),
			FlyingChars:  splitRunes(fmt.Sprintf("%s%s%s应", yingLine.PosName, yingLine.LiuQin, yingLine.Branch)),
			SourceLabel:  yingLine.PosName + "·应爻",
			SourceLinePos: yingLine.Pos,
			TargetActor:  "target",
			Element:      targetState.Element,
			Polarity:     "positive",
			Intensity:    "medium",
			SceneKey:     "assemble_target",
			SceneDesc:    "用神持世合一，应爻作为外境呼应显现右侧",
			Narration:    fmt.Sprintf("用神「%s」持世，主事与求测人合一，主动权紧握手中。", targetLiuQin),
			ShiAfter:     shiState,
			TargetAfter:  targetState,
		})
	}

	// Collect active & inactive lines
	if yingLine.IsMoving || yingLine.IsHiddenMove {
		activeLineSet[yingLine.Pos] = true
	}
	var activeLines, inactiveLines []int
	for pos := 1; pos <= 6; pos++ {
		if activeLineSet[pos] {
			activeLines = append(activeLines, pos)
		} else {
			inactiveLines = append(inactiveLines, pos)
		}
	}

	// Act 3: Verdict, YingQi, Table Fade & Side-by-Side Finale
	verdict := computeVerdict(chart, shiState, targetState, yongOnShi, yongOnYing)
	yingQiList, yingQiShort, yingQiDatesShort, yingQiMonthsShort, yingQiReasonShort := computeYingQi(chart, shiState, targetState, sanHeMatches)

	timeline = append(timeline, TimelineEvent{
		ID:            nextID(),
		Act:           "finale",
		Phase:         "finale",
		SourceType:    "system",
		Title:         fmt.Sprintf("世应合参断卦 · 【%s】", verdict.Grade),
		RoleBadge:     "终局断卦",
		ReasonTitle:   "为什么得出此吉凶？",
		ReasonDetail:  fmt.Sprintf("世爻最终气势 %d（%s），用神最终气势 %d（%s），且%s。综合评定为【%s】。", shiState.Power, shiState.StatusTag, targetState.Power, targetState.StatusTag, verdict.ShiYingRelation, verdict.Grade),
		SourceLabel:   "终局合盘",
		TargetActor:   "both",
		Element:       targetState.Element,
		Polarity:      map[string]string{"auspicious": "positive", "ominous": "negative", "neutral": "neutral"}[verdict.Tone],
		Intensity:     "strong",
		SceneKey:      "finale_stamp",
		SceneDesc:     fmt.Sprintf("断卦结论：%s；核心应期：%s", verdict.Grade, yingQiShort),
		Narration:     fmt.Sprintf("推演落定：%s。%s 预计应期：%s。", verdict.Grade, verdict.Headline, yingQiShort),
		InactiveLines: inactiveLines,
		ShiAfter:      shiState,
		TargetAfter:   targetState,
	})

	// Build detailed report sections
	reportSections := buildReportSections(chart, relations, targetLiuQin, shiState, targetState, verdict, yingQiList, timeline)

	// Build DeepSeek verification & deep-reading prompt
	deepSeekPrompt := buildDeepSeekFinalPrompt(chart, relations, targetLiuQin, shiState, targetState, verdict, yingQiList)

	yingSummary := fmt.Sprintf("应爻落%s（%s%s%s，月令%s，%s）", yingLine.PosName, yingLine.LiuQin, yingLine.Branch, yingLine.Element, yingLine.StrengthLevel, yingLine.DayRel)

	return &AnalysisResult{
		TargetLiuQin:      targetLiuQin,
		TargetDescription: liuQinRefText[targetLiuQin],
		YongOnYing:        yongOnYing,
		YongOnShi:         yongOnShi,
		YingLineSummary:   yingSummary,
		InitialShi:        initialShi,
		InitialTarget:     initialTarget,
		FinalShi:          shiState,
		FinalTarget:       targetState,
		ActiveLines:       activeLines,
		InactiveLines:     inactiveLines,
		Timeline:          timeline,
		Verdict:           verdict,
		YingQiShort:       yingQiShort,
		YingQiDatesShort:  yingQiDatesShort,
		YingQiMonthsShort: yingQiMonthsShort,
		YingQiReasonShort: yingQiReasonShort,
		YingQiList:        yingQiList,
		ReportSections:    reportSections,
		DeepSeekPrompt:    deepSeekPrompt,
	}, nil
}

func buildInitialActorState(line liuyao.YaoLine, fu *liuyao.FuShenInfo, fuHostPos int, label string, isYingOverlap bool) ActorVisualState {
	if fu != nil {
		// FuShen actor starts buried under Fly line
		return ActorVisualState{
			LinePos:       fuHostPos,
			Label:         label,
			SubLabel:      fmt.Sprintf("伏于%s%s下 · %s%s", line.PosName, line.Branch, fu.Branch, fu.Element),
			LiuQin:        fu.LiuQin,
			Branch:        fu.Branch,
			Element:       fu.Element,
			IsFuShen:      true,
			IsYingOverlap: isYingOverlap,
			Power:         36,
			Opacity:       0.55,
			TombState:     "none",
			BoundState:    "none",
			HiddenState:   "buried",
			StatusTag:     "伏藏待出",
			SceneKey:      "hidden_buried",
		}
	}

	basePower := 50
	switch line.StrengthLevel {
	case "旺":
		basePower = 66
	case "相":
		basePower = 60
	case "休":
		basePower = 48
	case "囚":
		basePower = 42
	case "死":
		basePower = 36
	}

	opacity := 1.0
	tombState := "none"
	boundState := "none"
	cracked := line.IsMonthBroken || line.IsDayBroken
	statusParts := []string{}

	if line.IsVoid {
		opacity = 0.28
		basePower -= 12
		statusParts = append(statusParts, "旬空虚化")
	}
	if line.InDayTomb {
		tombState = "trapped"
		basePower -= 10
		statusParts = append(statusParts, "入墓受困")
	}
	if line.MonthRel == "月合" || line.DayRel == "日合" {
		if line.IsMoving {
			boundState = "chained"
			statusParts = append(statusParts, "合绊牵制")
		}
	}
	if cracked {
		basePower -= 14
		if line.IsMonthBroken {
			statusParts = append(statusParts, "月破受损")
		} else {
			statusParts = append(statusParts, "日破受损")
		}
	}
	if len(statusParts) == 0 {
		statusParts = append(statusParts, fmt.Sprintf("月令%s气", line.StrengthLevel))
	}

	return ActorVisualState{
		LinePos:       line.Pos,
		Label:         label,
		SubLabel:      fmt.Sprintf("%s · %s%s%s", line.PosName, line.LiuQin, line.Branch, line.Element),
		LiuQin:        line.LiuQin,
		Branch:        line.Branch,
		Element:       line.Element,
		IsFuShen:      false,
		IsYingOverlap: isYingOverlap,
		Power:         clamp(basePower, 10, 95),
		Opacity:       opacity,
		TombState:     tombState,
		BoundState:    boundState,
		HiddenState:   "none",
		Cracked:       cracked,
		StatusTag:     strings.Join(statusParts, " · "),
		SceneKey:      "idle",
	}
}

func splitRunes(s string) []string {
	var out []string
	for _, r := range s {
		if r == ' ' || r == '·' {
			continue
		}
		out = append(out, string(r))
	}
	return out
}

func cosmicRel(brIdx int, elem string, actor *ActorVisualState) (polarity, intensity string, isClashing bool) {
	actorBrIdx := branchIndexOf(actor.Branch)
	if actorBrIdx == brIdx {
		return "positive", "strong", false
	}
	if isClash(brIdx, actorBrIdx) {
		if actor.Opacity < 0.8 || actor.TombState == "trapped" || actor.BoundState == "chained" {
			return "positive", "strong", true
		}
		if liuyao.ElementGenerates(elem, actor.Element) {
			return "positive", "medium", true
		}
		return "negative", "strong", true
	}
	if isCombine(brIdx, actorBrIdx) {
		if liuyao.ElementControls(elem, actor.Element) {
			return "negative", "weak", false
		}
		return "positive", "medium", false
	}
	if liuyao.ElementGenerates(elem, actor.Element) {
		return "positive", "strong", false
	}
	if elem == actor.Element {
		return "positive", "medium", false
	}
	if liuyao.ElementControls(elem, actor.Element) {
		return "negative", "medium", false
	}
	if liuyao.ElementGenerates(actor.Element, elem) {
		return "negative", "weak", false
	}
	return "neutral", "weak", false
}

func applySingleCosmic(
	nextID func() string,
	actName, who, sourceType, kind, ganZhi, brName string,
	brIdx int,
	elem string,
	actor *ActorVisualState,
	shiState, targetState *ActorVisualState,
) *TimelineEvent {
	pol, inten, isClashing := cosmicRel(brIdx, elem, actor)
	if pol == "neutral" {
		return nil
	}

	trans := computeSpecialTransition(actor, pol, inten, isClashing)

	// Decide Sun/Moon symbolic scene key + reason title/detail
	actorBrIdx := branchIndexOf(actor.Branch)
	roleBadge := kind
	rTitle := ""
	rDetail := ""
	sceneKey := ""
	sceneDesc := ""

	if sourceType == "day" {
		if pol == "positive" {
			sceneKey = "sun_pos_" + inten
			sceneDesc = "「日辰」文字飞至侧上方化作炽烈金日，洒下温暖光芒照耀小人"
		} else {
			sceneKey = "sun_neg_" + inten
			sceneDesc = "「日辰」文字飞至侧上方化作烈日灼光/日蚀暗影，向小人施加压力"
		}
	} else {
		if pol == "positive" {
			sceneKey = "moon_pos_" + inten
			sceneDesc = "「月建」文字飞至侧上方化作皎洁星月轮盘，洒下清辉滋养小人"
		} else {
			sceneKey = "moon_neg_" + inten
			sceneDesc = "「月建」文字飞至侧上方化作寒月裂轮，卷起朔风压制小人"
		}
	}

	if actorBrIdx == brIdx {
		roleBadge = kind + "临值"
		rTitle = fmt.Sprintf("为什么受%s强力旺相照耀？", kind)
		rDetail = fmt.Sprintf("%s为「%s」（%s），与%s地支完全相同（并临当权），能量最旺，如日月当空直接照耀加持！", kind, ganZhi, elem, actor.Label)
	} else if isClashing && pol == "positive" {
		roleBadge = kind + "冲救"
		rTitle = fmt.Sprintf("为什么%s相冲反而是好事？", kind)
		rDetail = fmt.Sprintf("%s「%s」与%s（%s）相冲，但因%s正处空亡/入墓/合绊之中，所谓「空逢冲则实、墓逢冲则开」，此冲正好把它冲醒解救出来！", kind, ganZhi, actor.Label, actor.Branch, actor.Label)
	} else if isClashing {
		roleBadge = kind + "直冲"
		rTitle = fmt.Sprintf("为什么受%s冲克受损？", kind)
		rDetail = fmt.Sprintf("%s「%s」与%s（%s）地支六冲（%s%s相冲），%s当权来冲，导致根基震动、气力受损。", kind, ganZhi, actor.Label, actor.Branch, brName, actor.Branch, kind)
	} else if liuyao.ElementGenerates(elem, actor.Element) {
		roleBadge = kind + "生扶"
		rTitle = fmt.Sprintf("为什么%s能生扶%s？", kind, actor.Label)
		rDetail = fmt.Sprintf("%s「%s」属%s，%s属%s，五行构成「%s生%s」。%s掌管时令大权，主动生助如同天降甘霖阳光，令其元气大增！", kind, ganZhi, elem, actor.Label, actor.Element, elem, actor.Element, kind)
	} else if elem == actor.Element {
		roleBadge = kind + "比扶"
		rTitle = fmt.Sprintf("为什么%s能扶助%s？", kind, actor.Label)
		rDetail = fmt.Sprintf("%s「%s」与%s同属「%s」五行，同类相帮谓之「扶」，得令帮扶底气更足。", kind, ganZhi, actor.Label, elem)
	} else if isCombine(brIdx, actorBrIdx) && pol == "positive" {
		roleBadge = kind + "相合"
		rTitle = fmt.Sprintf("为什么%s合起%s？", kind, actor.Label)
		rDetail = fmt.Sprintf("%s「%s」与%s（%s）构成地支六合（%s%s合），如同得到当权者青睐拉拢，得合生助。", kind, ganZhi, actor.Label, actor.Branch, brName, actor.Branch)
	} else if liuyao.ElementControls(elem, actor.Element) {
		roleBadge = kind + "克制"
		rTitle = fmt.Sprintf("为什么受%s克制？", kind)
		rDetail = fmt.Sprintf("%s「%s」属%s，%s属%s，五行构成「%s克%s」，当令之气自上而下压制，令其难以舒展。", kind, ganZhi, elem, actor.Label, actor.Element, elem, actor.Element)
	} else {
		roleBadge = kind + "泄耗"
		rTitle = fmt.Sprintf("为什么被%s轻微泄气？", kind)
		rDetail = fmt.Sprintf("%s（%s）去生%s（%s），自身能量向外输出有所损耗，气力略减。", actor.Label, actor.Element, kind, elem)
	}

	applyEffectToActor(actor, elem, pol, inten, trans, sceneKey)

	return &TimelineEvent{
		ID:                nextID(),
		Act:               actName,
		Phase:             "month_day",
		SourceType:        sourceType,
		Title:             fmt.Sprintf("%s「%s」化象作用%s", kind, ganZhi, actor.Label),
		RoleBadge:         roleBadge,
		ReasonTitle:       rTitle,
		ReasonDetail:      rDetail,
		FlyingChars:       splitRunes(kind + ganZhi + elem),
		SourceLabel:       fmt.Sprintf("%s · %s%s", kind, brName, elem),
		TargetActor:       who,
		Element:           elem,
		Polarity:          pol,
		Intensity:         inten,
		SceneKey:          sceneKey,
		SceneDesc:         sceneDesc,
		SpecialTransition: trans,
		Narration:         rDetail + " " + transitionExplain(trans),
		ShiAfter:          *shiState,
		TargetAfter:       *targetState,
	}
}

func evaluateChangedDetailed(mover liuyao.YaoLine, ch *liuyao.ChangedYaoInfo, actorLabel string) (pol, inten, rTitle, rDetail, trans string) {
	for _, t := range ch.ChangeTags {
		switch t {
		case "回头生":
			return "positive", "strong",
				"为什么是「回头生」大吉？",
				fmt.Sprintf("%s发动后化出变爻%s%s，变爻（%s）反过来生本爻（%s），就像自己一步步走出了强力后援，源源不断给自己补血！", mover.PosName, ch.Branch, ch.Element, ch.Element, mover.Element),
				"self_boost"
		case "化进神":
			return "positive", "strong",
				"为什么是「化进神」？",
				fmt.Sprintf("%s由%s化出同五行且更旺的%s（%s进%s），代表事情越做越大、能量节节攀升！", mover.PosName, mover.Branch, ch.Branch, mover.Branch, ch.Branch),
				"self_boost"
		case "回头克":
			return "negative", "strong",
				"为什么是「回头克」大忌？",
				fmt.Sprintf("%s发动却化出变爻%s%s反过来克自己（%s克%s），如同刚迈出一步就被结果反噬，力量大损！", mover.PosName, ch.Branch, ch.Element, ch.Element, mover.Element),
				"self_hurt"
		case "化退神":
			return "negative", "medium",
				"为什么是「化退神」？",
				fmt.Sprintf("%s由%s退化为%s（%s退%s），代表后劲不足、心生退意或规模逐步收缩。", mover.PosName, mover.Branch, ch.Branch, mover.Branch, ch.Branch),
				""
		case "化墓":
			return "negative", "medium",
				"为什么动而「化墓」受困？",
				fmt.Sprintf("%s发动化出%s，恰是自身%s五行的墓库，等于自己主动走进了牢笼，手脚被束缚。", mover.PosName, ch.Branch, mover.Element),
				"enter_tomb"
		case "化绝":
			return "negative", "strong",
				"为什么动而「化绝」？",
				fmt.Sprintf("%s发动化入十二长生「绝」地（%s），气数衰竭、难以为继。", mover.PosName, ch.Branch),
				""
		case "化冲":
			return "negative", "medium",
				"为什么「化冲（反吟）」不稳？",
				fmt.Sprintf("%s化出%s与自身六冲，说明想法或局势反复折腾、进退摇摆。", mover.PosName, ch.Branch),
				""
		}
	}
	_ = actorLabel
	return "neutral", "weak", "", "", ""
}

func applyMoverDetailed(
	nextID func() string,
	actName string,
	mover liuyao.YaoLine,
	actor *ActorVisualState,
	who string,
	shiState, targetState *ActorVisualState,
	chart *liuyao.DivinationChart,
	yuanShenPos int,
) *TimelineEvent {
	actorBrIdx := branchIndexOf(actor.Branch)
	clashing := isClash(mover.BranchIdx, actorBrIdx)
	combining := isCombine(mover.BranchIdx, actorBrIdx)

	moverStrength := "medium"
	if isStrongByMonth(mover.StrengthLevel) || mover.MonthRel == "临月建" || mover.DayRel == "临日辰" {
		moverStrength = "strong"
	} else if mover.StrengthLevel == "囚" || mover.StrengthLevel == "死" || mover.IsMonthBroken || mover.IsVoid {
		moverStrength = "weak"
	}
	if mover.IsMoving && mover.Changed != nil {
		for _, t := range mover.Changed.ChangeTags {
			if t == "回头生" || t == "化进神" {
				moverStrength = "strong"
			} else if t == "回头克" || t == "化退神" || t == "化空" || t == "化绝" {
				moverStrength = "weak"
			}
		}
	}

	moveType := "明动"
	if mover.IsHiddenMove && !mover.IsMoving {
		moveType = "日冲暗动"
	}

	// Mediation / 通关 (贪生忘克)
	if yuanShenPos > 0 && liuyao.ElementControls(mover.Element, actor.Element) {
		ys := chart.Lines[yuanShenPos-1]
		if liuyao.ElementGenerates(mover.Element, ys.Element) {
			trans := computeSpecialTransition(actor, "positive", "medium", false)
			sceneKey, sceneDesc := describeElementScene(ys.Element, "positive", "medium")
			applyEffectToActor(actor, ys.Element, "positive", "medium", trans, sceneKey)
			rTitle := "为什么「忌神」克不到，反而通关生扶？"
			rDetail := fmt.Sprintf("%s（%s）原本克制%s（%s）是忌神，但卦中%s（%s，原神）同时发动！五行构成「%s生%s、%s生%s」连续相生，称为「贪生忘克」通关，阻力被完美转化为助力！",
				lineShortTag(mover), mover.Element, actor.Label, actor.Element, lineShortTag(ys), ys.Element,
				mover.Element, ys.Element, ys.Element, actor.Element)
			return &TimelineEvent{
				ID:                nextID(),
				Act:               actName,
				Phase:             "mediation",
				SourceType:        "line",
				Title:             fmt.Sprintf("贪生忘克通关（%s → %s 转生 %s）", mover.Branch, ys.Branch, actor.Branch),
				RoleBadge:         "贪生忘克 · 通关",
				ReasonTitle:       rTitle,
				ReasonDetail:      rDetail,
				FlyingChars:       splitRunes(fmt.Sprintf("%s%s转%s%s", mover.Branch, mover.Element, ys.Branch, ys.Element)),
				SourceLabel:       fmt.Sprintf("%s → %s 通关", lineShortTag(mover), lineShortTag(ys)),
				SourceLinePos:     mover.Pos,
				TargetActor:       who,
				Element:           ys.Element,
				Polarity:          "positive",
				Intensity:         "medium",
				SceneKey:          sceneKey,
				SceneDesc:         sceneDesc,
				SpecialTransition: "mediation_convert",
				Narration:         rDetail + " " + transitionExplain(trans),
				ShiAfter:          *shiState,
				TargetAfter:       *targetState,
			}
		}
	}

	pol := ""
	roleBadge := ""
	rTitle := ""
	rDetail := ""
	actionName := ""

	if clashing && (actor.TombState == "trapped" || actor.TombState == "peeking" || actor.Opacity < 0.8 || actor.BoundState == "chained" || actor.HiddenState == "buried") {
		pol = "positive"
		roleBadge = "动爻冲救"
		actionName = "冲开解困"
		rTitle = fmt.Sprintf("为什么%s发动相冲反而是解救？", lineShortTag(mover))
		rDetail = fmt.Sprintf("%s（%s）%s直冲%s（%s），因为%s正被空亡/入墓/合绊困住，动爻一冲恰如破门救人，把困局震开！", lineShortTag(mover), mover.Element, moveType, actor.Label, actor.Branch, actor.Label)
	} else if liuyao.ElementGenerates(mover.Element, actor.Element) {
		pol = "positive"
		roleBadge = "原神 · 生扶"
		actionName = "生扶"
		rTitle = fmt.Sprintf("为什么%s是「原神」？", lineShortTag(mover))
		rDetail = fmt.Sprintf("六爻中「生助目标之爻」称为原神。%s（%s）%s，五行「%s生%s」，主动向%s输送源头活水，力量强度为「%s」。",
			lineShortTag(mover), mover.Element, moveType, mover.Element, actor.Element, actor.Label, strengthCN(moverStrength))
	} else if mover.Element == actor.Element && !clashing {
		pol = "positive"
		roleBadge = "同类比扶"
		actionName = "帮扶"
		if moverStrength == "strong" {
			moverStrength = "medium"
		}
		rTitle = fmt.Sprintf("为什么%s能帮扶%s？", lineShortTag(mover), actor.Label)
		rDetail = fmt.Sprintf("%s与%s同属「%s」五行，%s来助属于「同类比扶」，多了一股同频协作的力量，强度为「%s」。",
			lineShortTag(mover), actor.Label, mover.Element, moveType, strengthCN(moverStrength))
	} else if liuyao.ElementControls(mover.Element, actor.Element) {
		pol = "negative"
		roleBadge = "忌神 · 克制"
		actionName = "克制"
		rTitle = fmt.Sprintf("为什么%s是「忌神」？", lineShortTag(mover))
		rDetail = fmt.Sprintf("六爻中「克制目标之爻」称为忌神。%s（%s）%s，五行「%s克%s」，直接对%s构成压制与阻力，破坏强度为「%s」。",
			lineShortTag(mover), mover.Element, moveType, mover.Element, actor.Element, actor.Label, strengthCN(moverStrength))
	} else if clashing {
		pol = "negative"
		roleBadge = "动爻相冲"
		actionName = "冲散"
		rTitle = fmt.Sprintf("为什么%s发动冲克%s？", lineShortTag(mover), actor.Label)
		rDetail = fmt.Sprintf("%s（%s）%s与%s（%s）构成地支六冲，平白掀起波澜震荡，削弱其稳定度。", lineShortTag(mover), mover.Branch, moveType, actor.Label, actor.Branch)
	} else if combining {
		pol = "positive"
		roleBadge = "动爻相合"
		actionName = "相合"
		moverStrength = "weak"
		rTitle = fmt.Sprintf("为什么%s与%s相合？", lineShortTag(mover), actor.Label)
		rDetail = fmt.Sprintf("%s（%s）%s与%s（%s）成地支六合，产生牵连吸引，带来温和助力。", lineShortTag(mover), mover.Branch, moveType, actor.Label, actor.Branch)
	} else {
		return nil
	}

	trans := computeSpecialTransition(actor, pol, moverStrength, clashing)
	if tombBranchOf(actor.Element) == mover.BranchIdx && actor.TombState == "none" && pol == "negative" {
		trans = "enter_tomb"
		rDetail += fmt.Sprintf(" 且%s恰为%s之墓库，直接将其收入墓中！", mover.Branch, actor.Element)
	}

	sceneKey, sceneDesc := describeElementScene(mover.Element, pol, moverStrength)
	applyEffectToActor(actor, mover.Element, pol, moverStrength, trans, sceneKey)

	return &TimelineEvent{
		ID:                nextID(),
		Act:               actName,
		Phase:             "moving_line",
		SourceType:        "line",
		Title:             fmt.Sprintf("%s %s %s", lineShortTag(mover), actionName, actor.Label),
		RoleBadge:         roleBadge,
		ReasonTitle:       rTitle,
		ReasonDetail:      rDetail,
		FlyingChars:       splitRunes(fmt.Sprintf("%s%s%s%s", mover.PosName, mover.LiuQin, mover.Branch, mover.Element)),
		SourceLabel:       fmt.Sprintf("%s · %s%s", mover.PosName, mover.Branch, mover.Element),
		SourceLinePos:     mover.Pos,
		TargetActor:       who,
		Element:           mover.Element,
		Polarity:          pol,
		Intensity:         moverStrength,
		SceneKey:          sceneKey,
		SceneDesc:         sceneDesc,
		SpecialTransition: trans,
		Narration:         rDetail + " " + transitionExplain(trans),
		ShiAfter:          *shiState,
		TargetAfter:       *targetState,
	}
}

func strengthCN(inten string) string {
	switch inten {
	case "strong":
		return "强"
	case "medium":
		return "中"
	default:
		return "弱"
	}
}

func computeSpecialTransition(actor *ActorVisualState, pol, inten string, isClashing bool) string {
	if pol != "positive" {
		return ""
	}
	// Priority 1: Tomb rescue (入墓小人打破墓库 / 打洞露头)
	if actor.TombState == "trapped" {
		if inten == "strong" || isClashing {
			return "tomb_shatter"
		}
		return "tomb_peek_hole"
	}
	if actor.TombState == "peeking" {
		return "tomb_shatter"
	}
	// Priority 2: Void solidification (空亡小人变实 / 稍微变实)
	if actor.Opacity < 0.95 {
		if inten == "strong" || isClashing || actor.Opacity >= 0.55 {
			return "void_full_solid"
		}
		return "void_partial_solid"
	}
	// Priority 3: Bound chain break
	if actor.BoundState == "chained" && (isClashing || inten == "strong") {
		return "chain_break"
	}
	// Priority 4: FuShen hidden emergence
	if actor.HiddenState == "buried" {
		if inten == "strong" || isClashing {
			return "hidden_emerge"
		}
		return "hidden_peek"
	}
	if actor.HiddenState == "peeking" {
		return "hidden_emerge"
	}
	return ""
}

func transitionExplain(trans string) string {
	switch trans {
	case "tomb_shatter":
		return "力量强劲，小人直接打破关着它的墓库破茧而出！"
	case "tomb_peek_hole":
		return "生扶程度尚轻，小人在墓库壁上打出一个洞探头透气，总算能喘口气。"
	case "void_full_solid":
		return "受强力生扶/冲空，原本虚化的空亡小人彻底凝实落地！"
	case "void_partial_solid":
		return "得轻度生扶，空亡小人稍微变实了几分，但仍需后续助力完全填实。"
	case "chain_break":
		return "合绊锁链崩断，小人重获自由！"
	case "hidden_emerge":
		return "伏神冲破飞神遮蔽，昂首显露登场！"
	case "hidden_peek":
		return "伏神得助微微抬头露面，尚未完全透出。"
	case "enter_tomb":
		return "小人被收入墓库牢笼之中，暂时受困。"
	case "mediation_convert":
		return "危机被成功化解，反成助力！"
	}
	return ""
}

func applyEffectToActor(actor *ActorVisualState, elem, pol, inten, trans, sceneKey string) {
	delta := 8
	switch inten {
	case "weak":
		delta = 7
	case "medium":
		delta = 14
	case "strong":
		delta = 22
	}

	if pol == "positive" {
		actor.Power = clamp(actor.Power+delta, 5, 100)
		if inten == "strong" {
			actor.BuffLevel = minInt(3, actor.BuffLevel+2)
		} else {
			actor.BuffLevel = minInt(3, actor.BuffLevel+1)
		}
		if actor.DamageLevel > 0 {
			actor.DamageLevel--
		}
		if actor.Cracked && inten == "strong" {
			actor.Cracked = false
		}
		actor.Charred = false
		actor.Soaked = false
	} else if pol == "negative" {
		actor.Power = clamp(actor.Power-delta, 5, 100)
		if inten == "strong" {
			actor.DamageLevel = minInt(3, actor.DamageLevel+2)
		} else {
			actor.DamageLevel = minInt(3, actor.DamageLevel+1)
		}
		if actor.BuffLevel > 0 {
			actor.BuffLevel--
		}
		if elem == "火" && inten == "strong" {
			actor.Charred = true
		}
		if elem == "水" && (inten == "medium" || inten == "strong") {
			actor.Soaked = true
		}
	}

	// Apply special state transitions
	switch trans {
	case "tomb_shatter":
		actor.TombState = "broken"
		actor.Power = clamp(actor.Power+8, 5, 100)
	case "tomb_peek_hole":
		actor.TombState = "peeking"
	case "void_full_solid":
		actor.Opacity = 1.0
		actor.Power = clamp(actor.Power+8, 5, 100)
	case "void_partial_solid":
		actor.Opacity = 0.62
	case "chain_break":
		actor.BoundState = "freed"
	case "hidden_emerge":
		actor.HiddenState = "emerged"
		actor.Opacity = 1.0
	case "hidden_peek":
		actor.HiddenState = "peeking"
		actor.Opacity = 0.78
	case "enter_tomb":
		actor.TombState = "trapped"
	}

	actor.SceneKey = sceneKey
	actor.StatusTag = summarizeActorStatus(*actor)
}

func summarizeActorStatus(a ActorVisualState) string {
	var tags []string
	switch a.TombState {
	case "trapped":
		tags = append(tags, "困于墓库")
	case "peeking":
		tags = append(tags, "破洞探头喘气")
	case "broken":
		tags = append(tags, "已破墓而出")
	}
	if a.Opacity < 0.45 {
		tags = append(tags, "空亡虚浮")
	} else if a.Opacity < 0.9 {
		tags = append(tags, "渐趋凝实")
	}
	if a.BoundState == "chained" {
		tags = append(tags, "受合牵制")
	}
	if a.HiddenState == "buried" {
		tags = append(tags, "伏藏未出")
	} else if a.HiddenState == "peeking" {
		tags = append(tags, "伏神初露")
	}
	if a.Cracked {
		tags = append(tags, "带破损")
	}
	if a.Charred {
		tags = append(tags, "焦头烂额")
	} else if a.Soaked {
		tags = append(tags, "涉水受困")
	}
	if len(tags) == 0 {
		if a.Power >= 75 {
			tags = append(tags, "气盛充盈")
		} else if a.Power >= 55 {
			tags = append(tags, "稳健有气")
		} else if a.Power >= 38 {
			tags = append(tags, "气力偏弱")
		} else {
			tags = append(tags, "衰弱吃力")
		}
	}
	return strings.Join(tags, " · ")
}

func computeVerdict(chart *liuyao.DivinationChart, shi, target ActorVisualState, yongOnShi, yongOnYing bool) VerdictInfo {
	// Weighted score: Target (用神) 55%, Shi (世爻) 30%, Shi-Target relation 15%
	relBonus := 0
	relDesc := ""
	if yongOnShi {
		relBonus = 12
		relDesc = "用神持世（事来就我，主动权在自己手中）"
	} else if liuyao.ElementGenerates(target.Element, shi.Element) {
		relBonus = 10
		relDesc = fmt.Sprintf("用神(%s)生世(%s)（事来顺我、得利轻松）", target.Element, shi.Element)
	} else if isCombine(branchIndexOf(target.Branch), branchIndexOf(shi.Branch)) {
		relBonus = 10
		relDesc = fmt.Sprintf("用神(%s)与世爻(%s)相合（情投意合、水到渠成）", target.Branch, shi.Branch)
	} else if target.Element == shi.Element {
		relBonus = 6
		relDesc = fmt.Sprintf("用神与世爻同属%s（比和顺遂）", shi.Element)
	} else if liuyao.ElementControls(shi.Element, target.Element) {
		relBonus = 2
		relDesc = fmt.Sprintf("世爻(%s)克用神(%s)（主动争取可得，略费心力）", shi.Element, target.Element)
	} else if liuyao.ElementGenerates(shi.Element, target.Element) {
		relBonus = -2
		relDesc = fmt.Sprintf("世爻(%s)生用神(%s)（自己付出较多，急于求成）", shi.Element, target.Element)
	} else {
		relBonus = -10
		relDesc = fmt.Sprintf("用神(%s)克世爻(%s)（事情反过来牵制自己，压力较大）", target.Element, shi.Element)
	}

	// Penalties for unresolved traps
	trapPenalty := 0
	if target.TombState == "trapped" {
		trapPenalty += 12
	} else if target.TombState == "peeking" {
		trapPenalty += 5
	}
	if target.Opacity < 0.45 {
		trapPenalty += 14
	}
	if target.HiddenState == "buried" {
		trapPenalty += 12
	}
	if target.Cracked {
		trapPenalty += 12
	}

	score := int(float64(target.Power)*0.58+float64(shi.Power)*0.32) + relBonus - trapPenalty
	score = clamp(score, 5, 98)

	var grade, tone, headline string
	switch {
	case score >= 78:
		grade = "大吉"
		tone = "auspicious"
		headline = "世用皆旺且多得生扶，大势顺遂，果断推进易有理想收获"
	case score >= 64:
		grade = "中吉"
		tone = "auspicious"
		headline = "根基稳固、助力占优，按部就班推进大概率能成"
	case score >= 52:
		grade = "小吉"
		tone = "auspicious"
		headline = "整体向好但略带小波折，借势发力、耐心等待时机可成"
	case score >= 42:
		grade = "平 · 先难后易"
		tone = "neutral"
		headline = "吉凶参半或暂遇阻隔，眼下不宜硬冲，待关键应期解困转机自来"
	case score >= 28:
		grade = "小凶"
		tone = "ominous"
		headline = "阻力明显或用神偏弱受困，强推事倍功半，宜先蛰伏避险"
	default:
		grade = "大凶"
		tone = "ominous"
		headline = "世用受损严重、忌神猖獗或受困无救，此事暂不宜贸然行动"
	}

	_ = yongOnYing
	_ = chart
	return VerdictInfo{
		Grade:           grade,
		Tone:            tone,
		Score:           score,
		Headline:        headline,
		ShiYingRelation: relDesc,
	}
}

func computeYingQi(chart *liuyao.DivinationChart, shi, target ActorVisualState, sanHe []sanHeMatch) ([]YingQiItem, string, string, string, string) {
	var list []YingQiItem
	targetBrIdx := branchIndexOf(target.Branch)
	shiBrIdx := branchIndexOf(shi.Branch)

	// Rule 1: Void -> 填实 / 冲空
	if target.Opacity < 0.95 {
		clashBr := calendar.Branches[clashOf(targetBrIdx)]
		list = append(list, YingQiItem{
			Branches: []string{target.Branch, clashBr},
			TimeHint: fmt.Sprintf("逢「%s」或「%s」之日/月", target.Branch, clashBr),
			RuleName: "旬空待填实/冲空",
			Reason:   fmt.Sprintf("用神%s落空亡，按「空逢冲则实、出空则不空」法则，行至%s（填实）或%s（冲空）之时方能真正落地。", target.Branch, target.Branch, clashBr),
			Priority: 100,
		})
	}

	// Rule 2: In Tomb -> 冲墓开库
	if target.TombState == "trapped" || target.TombState == "peeking" {
		tombBr := tombBranchOf(target.Element)
		openBr := calendar.Branches[clashOf(tombBr)]
		list = append(list, YingQiItem{
			Branches: []string{openBr},
			TimeHint: fmt.Sprintf("逢「%s」之日/月", openBr),
			RuleName: "入墓待冲墓开库",
			Reason:   fmt.Sprintf("用神%s入%s墓受困，需待%s冲开%s墓库（辰戌丑未相冲），方能破局见效。", target.Element, calendar.Branches[tombBr], openBr, calendar.Branches[tombBr]),
			Priority: 95,
		})
	}

	// Rule 3: Month/Day Broken -> 填实 / 合破 / 出月
	if target.Cracked {
		combBr := calendar.Branches[combineOf(targetBrIdx)]
		list = append(list, YingQiItem{
			Branches: []string{target.Branch, combBr},
			TimeHint: fmt.Sprintf("出本月后，或逢「%s」「%s」之日/月", target.Branch, combBr),
			RuleName: "破爻待填实/合破",
			Reason:   fmt.Sprintf("用神%s受损（月破/日破），短期难发力，需待出月或逢%s填实、%s合破补气之时转好。", target.Branch, target.Branch, combBr),
			Priority: 92,
		})
	}

	// Rule 4: FuShen -> 冲飞露伏 / 伏神临值
	if target.IsFuShen && target.LinePos > 0 {
		fly := chart.Lines[target.LinePos-1]
		clashFly := calendar.Branches[clashOf(fly.BranchIdx)]
		list = append(list, YingQiItem{
			Branches: []string{clashFly, target.Branch},
			TimeHint: fmt.Sprintf("逢「%s」或「%s」之日/月", clashFly, target.Branch),
			RuleName: "伏神待冲飞引出",
			Reason:   fmt.Sprintf("用神%s伏藏于飞神%s之下，逢%s冲开飞神压制，或逢%s临值当权时显露应验。", target.Branch, fly.Branch, clashFly, target.Branch),
			Priority: 90,
		})
	}

	// Rule 5: Bound -> 冲开合绊
	if target.BoundState == "chained" || shi.BoundState == "chained" {
		bIdx := targetBrIdx
		label := "用神"
		if target.BoundState != "chained" {
			bIdx = shiBrIdx
			label = "世爻"
		}
		unBind := calendar.Branches[clashOf(bIdx)]
		list = append(list, YingQiItem{
			Branches: []string{unBind},
			TimeHint: fmt.Sprintf("逢「%s」之日/月", unBind),
			RuleName: "合绊待冲开",
			Reason:   fmt.Sprintf("%s受合牵制，按「逢合待冲」原则，逢%s冲开羁绊后事情即有实质推进。", label, unBind),
			Priority: 85,
		})
	}

	// Rule 6: Half SanHe waiting for missing branch
	for _, m := range sanHe {
		if !m.Complete && m.Missing != "" {
			list = append(list, YingQiItem{
				Branches: []string{m.Missing},
				TimeHint: fmt.Sprintf("逢「%s」之日/月", m.Missing),
				RuleName: "三合待补齐",
				Reason:   fmt.Sprintf("卦中已有%s半合局，待行至%s补齐三合%s局之时，合力瞬间引爆。", m.Def.Name, m.Missing, m.Def.Element),
				Priority: 82,
			})
		}
	}

	// Rule 7: Moving target -> 逢值逢合; Static target -> 逢值逢冲
	if target.LinePos > 0 && !target.IsFuShen {
		tl := chart.Lines[target.LinePos-1]
		if tl.IsMoving || tl.IsHiddenMove {
			combBr := calendar.Branches[combineOf(targetBrIdx)]
			list = append(list, YingQiItem{
				Branches: []string{target.Branch, combBr},
				TimeHint: fmt.Sprintf("逢「%s」或「%s」之日/月", target.Branch, combBr),
				RuleName: "动而逢值/逢合",
				Reason:   fmt.Sprintf("用神%s发动，按「动而逢值、逢合为应」之法，行至%s临值或%s相合之时应验最快。", target.Branch, target.Branch, combBr),
				Priority: 78,
			})
		} else {
			clashBr := calendar.Branches[clashOf(targetBrIdx)]
			list = append(list, YingQiItem{
				Branches: []string{target.Branch, clashBr},
				TimeHint: fmt.Sprintf("逢「%s」或「%s」之日/月", target.Branch, clashBr),
				RuleName: "静而逢值/逢冲",
				Reason:   fmt.Sprintf("用神%s安静未动，按「静而逢值、逢冲而动」之法，逢%s临值或%s冲起之时见分晓。", target.Branch, target.Branch, clashBr),
				Priority: 70,
			})
		}
	}

	// Also if Shi is in tomb/void and not yet covered
	if shi.TombState == "trapped" {
		tombBr := tombBranchOf(shi.Element)
		openBr := calendar.Branches[clashOf(tombBr)]
		list = append(list, YingQiItem{
			Branches: []string{openBr},
			TimeHint: fmt.Sprintf("逢「%s」之日/月（世爻解困）", openBr),
			RuleName: "世爻出墓应期",
			Reason:   fmt.Sprintf("世爻自身入%s墓，待%s冲开墓库，求测人自身状态与主动权方能彻底打开。", calendar.Branches[tombBr], openBr),
			Priority: 75,
		})
	}

	// Sort by priority desc (simple bubble since tiny slice)
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			if list[j].Priority > list[i].Priority {
				list[i], list[j] = list[j], list[i]
			}
		}
	}
	if len(list) > 3 {
		list = list[:3]
	}

	// Enrich every YingQiItem with concrete upcoming Gregorian dates & solar-term months
	baseTime := calendar.NowEastEight()
	if parsed, err := time.Parse(time.RFC3339, chart.DateInfo.Timestamp); err == nil {
		baseTime = parsed.In(calendar.EastEightLocation())
	}
	for i := range list {
		var dates, months []string
		for _, br := range list[i].Branches {
			bIdx := branchIndexOf(br)
			dates = append(dates, calendar.UpcomingDayLabel(baseTime, bIdx))
			if m := calendar.UpcomingMonthLabel(baseTime, bIdx); m != "" {
				months = append(months, m)
			}
		}
		list[i].UpcomingDates = dates
		list[i].UpcomingMonths = months
	}

	primary := list[0]
	datesShort := "近期参考日：" + strings.Join(primary.UpcomingDates, " / ")
	monthsShort := "中期参考月：" + strings.Join(primary.UpcomingMonths, " / ")
	return list, primary.TimeHint, datesShort, monthsShort, fmt.Sprintf("%s：%s", primary.RuleName, primary.Reason)
}

func buildReportSections(chart *liuyao.DivinationChart, relations []RelationItem, targetLiuQin string, shi, target ActorVisualState, verdict VerdictInfo, yingQi []YingQiItem, timeline []TimelineEvent) []ReportSection {
	var sections []ReportSection

	// 1. Core overview
	sections = append(sections, ReportSection{
		Title:   "一、断卦总论与吉凶拆解",
		Content: fmt.Sprintf("本次所测以「%s」为主事用神，综合评分 %d / 100，判定为【%s】。%s", targetLiuQin, verdict.Score, verdict.Grade, verdict.Headline),
		Bullets: []string{
			fmt.Sprintf("世爻状态（求测人）：%s — 终局能量 %d/100（%s）", shi.SubLabel, shi.Power, shi.StatusTag),
			fmt.Sprintf("用神状态（%s）：%s — 终局能量 %d/100（%s）", targetLiuQin, target.SubLabel, target.Power, target.StatusTag),
			fmt.Sprintf("世用互动：%s", verdict.ShiYingRelation),
			fmt.Sprintf("卦象大格局：本卦「%s」（%s·%s）%s", chart.MainHex.Name, chart.MainHex.PalaceName, chart.MainHex.Generation, changedHexSuffix(chart)),
		},
	})

	// 2. Step-by-step replay (pure Liu Yao reasoning, no stage choreography directions)
	var stepBullets []string
	for _, ev := range timeline {
		if ev.Phase == "park" || ev.Phase == "finale" {
			continue
		}
		stepBullets = append(stepBullets, fmt.Sprintf("【%s】%s", ev.Title, ev.Narration))
	}
	sections = append(sections, ReportSection{
		Title:   "二、断卦推演全流程文字复盘",
		Content: "以下按先世爻（自身）、后用神与应爻（所问之事）的顺序，完整记录各个要素的生克依据：",
		Bullets: stepBullets,
	})

	// 3. YingQi details with concrete Gregorian dates & months
	var yqBullets []string
	for _, y := range yingQi {
		datePart := ""
		if len(y.UpcomingDates) > 0 {
			datePart = fmt.Sprintf("；近期对应公历日：%s", strings.Join(y.UpcomingDates, " / "))
		}
		monthPart := ""
		if len(y.UpcomingMonths) > 0 {
			monthPart = fmt.Sprintf("；中期对应公历月：%s", strings.Join(y.UpcomingMonths, " / "))
		}
		yqBullets = append(yqBullets, fmt.Sprintf("【%s】%s%s%s — %s", y.RuleName, y.TimeHint, datePart, monthPart, y.Reason))
	}
	yqBullets = append(yqBullets, "时间尺度提示：急事或短期安排优先参考「近期对应公历日」，中长期计划（如求职周期、项目合作、感情推进）优先参考「中期对应公历月」。")
	sections = append(sections, ReportSection{
		Title:   "三、应期推演与具体日期/月份参考",
		Content: "根据用神与世爻的空亡、墓库、破合、动静状态，已自动换算为对应公历日期与节气月份区间：",
		Bullets: yqBullets,
	})

	// 4. Practical advice
	var advice []string
	switch verdict.Tone {
	case "auspicious":
		advice = []string{
			"当前卦象整体顺畅，可抓住关键应期主动出击，不宜过度犹豫错失窗口。",
			"若推演过程中仍存在轻微克泄或小阻滞，提前做好细节核对即可顺利化解。",
		}
	case "neutral":
		advice = []string{
			"事情目前处于蓄力或卡点阶段，眼下硬推收效有限，更适合先完善准备、静待转机应期。",
			"注意观察动画中克制世用的那个六亲所代表的人事物，提前规避该方向的内耗。",
		}
	default:
		advice = []string{
			"卦象提示风险与阻力偏大，涉及重大资金、签约或情绪冲动的决定建议暂缓。",
			"先稳住自身阵脚（世爻），等冲开困局或外部条件改善后再重新评估。",
		}
	}
	if len(relations) > 0 {
		advice = append(advice, "可点击下方「AI 深度复核解析」，结合你具体的问题背景让 DeepSeek 交叉验算排盘与断语。")
	}
	sections = append(sections, ReportSection{
		Title:   "四、给求测人的务实参考建议",
		Content: "卦象反映的是当下趋势与能量分布，知势而后谋，方为易学本义：",
		Bullets: advice,
	})

	return sections
}

func changedHexSuffix(chart *liuyao.DivinationChart) string {
	if chart.ChangedHex == nil {
		return "（六爻皆静，无变卦）"
	}
	return fmt.Sprintf("，动变「%s」（%s）", chart.ChangedHex.Name, chart.ChangedHex.PalaceName)
}

func BuildAskLiuQinPrompt(chart *liuyao.DivinationChart) string {
	q := strings.TrimSpace(chart.Question)
	if q == "" {
		q = "【请在这里补充你想问的具体问题，例如：近期跳槽是否顺利 / 和某人的感情发展】"
	}
	var sb strings.Builder
	sb.WriteString("你是一位精通传统六爻纳甲（增删卜易派）的易学老师。我是一名六爻初学者，刚刚手动起了一卦，请帮我判断我问的问题应该选择哪个六亲作为主事用神，并说明简明易懂的理由。\n\n")
	sb.WriteString(fmt.Sprintf("- 求测人性别：%s\n", chart.Gender))
	sb.WriteString(fmt.Sprintf("- 所问之事：%s\n", q))
	sb.WriteString(fmt.Sprintf("- 起卦时间（东八区）：%s %s（%s，%s）\n", chart.DateInfo.SolarDate, chart.DateInfo.SolarTime, chart.DateInfo.LunarText, chart.DateInfo.SolarTermName))
	sb.WriteString(fmt.Sprintf("- 四柱干支：%s年 %s月 %s日 %s时（旬空：%s%s）\n",
		chart.DateInfo.Year.GanZhi, chart.DateInfo.Month.GanZhi, chart.DateInfo.Day.GanZhi, chart.DateInfo.Hour.GanZhi,
		chart.DateInfo.XunKong[0], chart.DateInfo.XunKong[1]))
	sb.WriteString(fmt.Sprintf("- 卦象：本卦《%s》（%s·%s）%s\n\n", chart.MainHex.Name, chart.MainHex.PalaceName, chart.MainHex.Generation, changedHexSuffix(chart)))
	sb.WriteString("六爻排盘明细（自上而下）：\n")
	writeChartLinesMarkdown(&sb, chart)
	sb.WriteString("\n请直接告诉我：\n1. 我这个问题最应该取哪一个六亲为主事用神（父母/兄弟/官鬼/妻财/子孙）？\n2. 是否需要同时兼看世爻、应爻或其他辅助六亲？\n3. 用小白能听懂的话简短解释一下原因。")
	return sb.String()
}

func buildDeepSeekFinalPrompt(chart *liuyao.DivinationChart, relations []RelationItem, targetLiuQin string, shi, target ActorVisualState, verdict VerdictInfo, yingQi []YingQiItem) string {
	q := strings.TrimSpace(chart.Question)
	if q == "" {
		q = "【可在此补充你的具体问题背景】"
	}
	var sb strings.Builder
	sb.WriteString("你是一位资深六爻纳甲命理师（熟悉《增删卜易》《卜筮正宗》）。请帮我完成两件事：\n")
	sb.WriteString("第一，严格核查下面程序的排盘（干支、旬空、纳甲、世应、六亲、伏神、六神）以及自动断卦逻辑是否有错误或遗漏；\n")
	sb.WriteString("第二，结合完整卦象、动变生克和我的问题，给出一份更细致、易懂的深度解读与行动建议。\n\n")
	sb.WriteString("### 一、基础信息\n")
	sb.WriteString(fmt.Sprintf("- 求测人性别：%s\n", chart.Gender))
	sb.WriteString(fmt.Sprintf("- 所问之事：%s\n", q))
	sb.WriteString(fmt.Sprintf("- 所选主事用神：%s\n", targetLiuQin))
	sb.WriteString(fmt.Sprintf("- 起卦时间（东八区）：%s %s（%s，%s）\n", chart.DateInfo.SolarDate, chart.DateInfo.SolarTime, chart.DateInfo.LunarText, chart.DateInfo.SolarTermName))
	sb.WriteString(fmt.Sprintf("- 四柱：%s年 %s月 %s日 %s时 | 旬空：%s%s（%s）\n",
		chart.DateInfo.Year.GanZhi, chart.DateInfo.Month.GanZhi, chart.DateInfo.Day.GanZhi, chart.DateInfo.Hour.GanZhi,
		chart.DateInfo.XunKong[0], chart.DateInfo.XunKong[1], chart.DateInfo.XunName))
	sb.WriteString(fmt.Sprintf("- 本卦：《%s》（%s·%s，世在%d爻，应在%d爻）%s\n\n",
		chart.MainHex.Name, chart.MainHex.PalaceName, chart.MainHex.Generation, chart.MainHex.ShiPos, chart.MainHex.YingPos, changedHexSuffix(chart)))

	sb.WriteString("### 二、完整排盘（自上而下）\n")
	writeChartLinesMarkdown(&sb, chart)

	sb.WriteString("\n### 三、程序识别到的生克与特殊关系\n")
	for _, r := range relations {
		sb.WriteString(fmt.Sprintf("- [%s] %s：%s\n", r.Category, r.Title, r.Summary))
	}

	sb.WriteString("\n### 四、程序自动断卦与应期结论（请你帮忙复核对不对）\n")
	sb.WriteString(fmt.Sprintf("- 断卦吉凶：%s（综合分 %d/100）— %s\n", verdict.Grade, verdict.Score, verdict.Headline))
	sb.WriteString(fmt.Sprintf("- 世爻终态：%s（%s，能量 %d）\n", shi.SubLabel, shi.StatusTag, shi.Power))
	sb.WriteString(fmt.Sprintf("- 用神终态：%s（%s，能量 %d）\n", target.SubLabel, target.StatusTag, target.Power))
	sb.WriteString(fmt.Sprintf("- 世用关系：%s\n", verdict.ShiYingRelation))
	for _, y := range yingQi {
		sb.WriteString(fmt.Sprintf("- 候选应期：%s | 近期公历日：%s | 中期公历月：%s（%s：%s）\n",
			y.TimeHint, strings.Join(y.UpcomingDates, " / "), strings.Join(y.UpcomingMonths, " / "), y.RuleName, y.Reason))
	}
	return sb.String()
}

func writeChartLinesMarkdown(sb *strings.Builder, chart *liuyao.DivinationChart) {
	for i := 5; i >= 0; i-- {
		l := chart.Lines[i]
		mark := "静"
		if l.Code == liuyao.OldYang {
			mark = "○(老阳动)"
		} else if l.Code == liuyao.OldYin {
			mark = "×(老阴动)"
		}
		sy := ""
		if l.IsShi {
			sy = "[世]"
		} else if l.IsYing {
			sy = "[应]"
		}
		fu := ""
		if l.FuShen != nil {
			fu = fmt.Sprintf(" | 伏神:%s%s%s(%s)", l.FuShen.LiuQin, l.FuShen.Branch, l.FuShen.Element, l.FuShen.FlyRel)
		}
		ch := ""
		if l.IsMoving && l.Changed != nil {
			ch = fmt.Sprintf(" -> 变:%s%s%s(%s)", l.Changed.LiuQin, l.Changed.Branch, l.Changed.Element, l.Changed.ChangeRelation)
		}
		badges := ""
		if len(l.StatusBadges) > 0 {
			badges = " {" + strings.Join(l.StatusBadges, ",") + "}"
		}
		sb.WriteString(fmt.Sprintf("- %s | %s | %s%s%s %s %s%s%s%s\n",
			l.PosName, l.SixGod, l.LiuQin, l.Branch, l.Element, mark, sy, badges, fu, ch))
	}
}

func branchIndexOf(br string) int {
	for i, b := range calendar.Branches {
		if b == br {
			return i
		}
	}
	return 0
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
