package liuyao

import (
	"fmt"

	"liuyao/internal/calendar"
)

// YaoCode: 6=老阴(动变阳), 7=少阳(静阳), 8=少阴(静阴), 9=老阳(动变阴)
type YaoCode int

const (
	OldYin    YaoCode = 6
	YoungYang YaoCode = 7
	YoungYin  YaoCode = 8
	OldYang   YaoCode = 9
)

func (c YaoCode) IsYang() bool {
	return c == YoungYang || c == OldYang
}

func (c YaoCode) IsMoving() bool {
	return c == OldYin || c == OldYang
}

func (c YaoCode) ChangedIsYang() bool {
	if c == OldYang {
		return false
	}
	if c == OldYin {
		return true
	}
	return c.IsYang()
}

func (c YaoCode) Label() string {
	switch c {
	case OldYang:
		return "老阳"
	case YoungYang:
		return "少阳"
	case YoungYin:
		return "少阴"
	case OldYin:
		return "老阴"
	default:
		return "未知"
	}
}

type Trigram struct {
	Key        string `json:"key"` // 3 bits from bottom to top, e.g. "111"
	Name       string `json:"name"`
	Nature     string `json:"nature"`
	Symbol     string `json:"symbol"`
	Element    string `json:"element"`
	InnerStems [3]string
	OuterStems [3]string
	InnerBr    [3]int // Branch index 0..11 (子=0..亥=11)
	OuterBr    [3]int
}

// Trigram keys are bottom-to-top (初, 二, 三爻): '1'=阳, '0'=阴.
var Trigrams = map[string]Trigram{
	"111": {Key: "111", Name: "乾", Nature: "天", Symbol: "☰", Element: "金", InnerStems: [3]string{"甲", "甲", "甲"}, OuterStems: [3]string{"壬", "壬", "壬"}, InnerBr: [3]int{0, 2, 4}, OuterBr: [3]int{6, 8, 10}},
	"110": {Key: "110", Name: "兑", Nature: "泽", Symbol: "☱", Element: "金", InnerStems: [3]string{"丁", "丁", "丁"}, OuterStems: [3]string{"丁", "丁", "丁"}, InnerBr: [3]int{5, 3, 1}, OuterBr: [3]int{11, 9, 7}},
	"101": {Key: "101", Name: "离", Nature: "火", Symbol: "☲", Element: "火", InnerStems: [3]string{"己", "己", "己"}, OuterStems: [3]string{"己", "己", "己"}, InnerBr: [3]int{3, 1, 11}, OuterBr: [3]int{9, 7, 5}},
	"100": {Key: "100", Name: "震", Nature: "雷", Symbol: "☳", Element: "木", InnerStems: [3]string{"庚", "庚", "庚"}, OuterStems: [3]string{"庚", "庚", "庚"}, InnerBr: [3]int{0, 2, 4}, OuterBr: [3]int{6, 8, 10}},
	"011": {Key: "011", Name: "巽", Nature: "风", Symbol: "☴", Element: "木", InnerStems: [3]string{"辛", "辛", "辛"}, OuterStems: [3]string{"辛", "辛", "辛"}, InnerBr: [3]int{1, 11, 9}, OuterBr: [3]int{7, 5, 3}},
	"010": {Key: "010", Name: "坎", Nature: "水", Symbol: "☵", Element: "水", InnerStems: [3]string{"戊", "戊", "戊"}, OuterStems: [3]string{"戊", "戊", "戊"}, InnerBr: [3]int{2, 4, 6}, OuterBr: [3]int{8, 10, 0}},
	"001": {Key: "001", Name: "艮", Nature: "山", Symbol: "☶", Element: "土", InnerStems: [3]string{"丙", "丙", "丙"}, OuterStems: [3]string{"丙", "丙", "丙"}, InnerBr: [3]int{4, 6, 8}, OuterBr: [3]int{10, 0, 2}},
	"000": {Key: "000", Name: "坤", Nature: "地", Symbol: "☷", Element: "土", InnerStems: [3]string{"乙", "乙", "乙"}, OuterStems: [3]string{"癸", "癸", "癸"}, InnerBr: [3]int{7, 5, 3}, OuterBr: [3]int{1, 11, 9}},
}

// hexagramNames indexed by lowerKey + upperKey (bottom 3 bits + top 3 bits).
var hexagramNames = map[string]string{
	// 乾下 (111)
	"111111": "乾为天", "111110": "泽天夬", "111101": "火天大有", "111100": "雷天大壮",
	"111011": "风天小畜", "111010": "水天需", "111001": "山天大畜", "111000": "地天泰",
	// 兑下 (110)
	"110111": "天泽履", "110110": "兑为泽", "110101": "火泽睽", "110100": "雷泽归妹",
	"110011": "风泽中孚", "110010": "水泽节", "110001": "山泽损", "110000": "地泽临",
	// 离下 (101)
	"101111": "天火同人", "101110": "泽火革", "101101": "离为火", "101100": "雷火丰",
	"101011": "风火家人", "101010": "水火既济", "101001": "山火贲", "101000": "地火明夷",
	// 震下 (100)
	"100111": "天雷无妄", "100110": "泽雷随", "100101": "火雷噬嗑", "100100": "震为雷",
	"100011": "风雷益", "100010": "水雷屯", "100001": "山雷颐", "100000": "地雷复",
	// 巽下 (011)
	"011111": "天风姤", "011110": "泽风大过", "011101": "火风鼎", "011100": "雷风恒",
	"011011": "巽为风", "011010": "水风井", "011001": "山风蛊", "011000": "地风升",
	// 坎下 (010)
	"010111": "天水讼", "010110": "泽水困", "010101": "火水未济", "010100": "雷水解",
	"010011": "风水涣", "010010": "坎为水", "010001": "山水蒙", "010000": "地水师",
	// 艮下 (001)
	"001111": "天山遁", "001110": "泽山咸", "001101": "火山旅", "001100": "雷山小过",
	"001011": "风山渐", "001010": "水山蹇", "001001": "艮为山", "001000": "地山谦",
	// 坤下 (000)
	"000111": "天地否", "000110": "泽地萃", "000101": "火地晋", "000100": "雷地豫",
	"000011": "风地观", "000010": "水地比", "000001": "山地剥", "000000": "坤为地",
}

var sixClashSet = map[string]bool{
	"乾为天": true, "兑为泽": true, "离为火": true, "震为雷": true,
	"巽为风": true, "坎为水": true, "艮为山": true, "坤为地": true,
	"天雷无妄": true, "雷天大壮": true,
}

var sixCombineSet = map[string]bool{
	"天地否": true, "地天泰": true, "地雷复": true, "雷地豫": true,
	"火山旅": true, "山火贲": true, "泽水困": true, "水泽节": true,
}

type PalaceMeta struct {
	PalaceKey     string
	PalaceName    string
	PalaceElement string
	Generation    string // 本宫, 一世..五世, 游魂, 归魂
	ShiPos        int    // 1..6
	YingPos       int    // 1..6
}

var palaceTable map[string]PalaceMeta

func init() {
	palaceTable = make(map[string]PalaceMeta, 64)
	palaceOrder := []string{"111", "110", "101", "100", "011", "010", "001", "000"}
	genDefs := []struct {
		name  string
		flips []int
		shi   int
		ying  int
	}{
		{"本宫", []int{}, 6, 3},
		{"一世", []int{0}, 1, 4},
		{"二世", []int{0, 1}, 2, 5},
		{"三世", []int{0, 1, 2}, 3, 6},
		{"四世", []int{0, 1, 2, 3}, 4, 1},
		{"五世", []int{0, 1, 2, 3, 4}, 5, 2},
		{"游魂", []int{0, 1, 2, 4}, 4, 1},
		{"归魂", []int{4}, 3, 6},
	}

	for _, pk := range palaceOrder {
		tri := Trigrams[pk]
		base := pk + pk // 6 bits bottom to top
		for _, gd := range genDefs {
			bits := []byte(base)
			for _, idx := range gd.flips {
				if bits[idx] == '1' {
					bits[idx] = '0'
				} else {
					bits[idx] = '1'
				}
			}
			key := string(bits)
			palaceTable[key] = PalaceMeta{
				PalaceKey:     pk,
				PalaceName:    tri.Name + "宫",
				PalaceElement: tri.Element,
				Generation:    gd.name,
				ShiPos:        gd.shi,
				YingPos:       gd.ying,
			}
		}
	}
}

// ElementRelation returns LiuQin relative to palaceElement (我).
func LiuQinOf(palaceElem, lineElem string) string {
	if palaceElem == lineElem {
		return "兄弟"
	}
	if ElementGenerates(lineElem, palaceElem) {
		return "父母"
	}
	if ElementGenerates(palaceElem, lineElem) {
		return "子孙"
	}
	if ElementControls(lineElem, palaceElem) {
		return "官鬼"
	}
	if ElementControls(palaceElem, lineElem) {
		return "妻财"
	}
	return "兄弟"
}

func ElementGenerates(from, to string) bool {
	switch from {
	case "木":
		return to == "火"
	case "火":
		return to == "土"
	case "土":
		return to == "金"
	case "金":
		return to == "水"
	case "水":
		return to == "木"
	}
	return false
}

func ElementControls(from, to string) bool {
	switch from {
	case "木":
		return to == "土"
	case "土":
		return to == "水"
	case "水":
		return to == "火"
	case "火":
		return to == "金"
	case "金":
		return to == "木"
	}
	return false
}

var SixGodsOrder = [6]string{"青龙", "朱雀", "勾陈", "螣蛇", "白虎", "玄武"}

func SixGodsForDayStem(dayStemIdx int) [6]string {
	var start int
	switch dayStemIdx {
	case 0, 1: // 甲乙
		start = 0
	case 2, 3: // 丙丁
		start = 1
	case 4: // 戊
		start = 2
	case 5: // 己
		start = 3
	case 6, 7: // 庚辛
		start = 4
	case 8, 9: // 壬癸
		start = 5
	}
	var out [6]string
	for i := 0; i < 6; i++ {
		out[i] = SixGodsOrder[(start+i)%6]
	}
	return out
}

type FuShenInfo struct {
	Stem       string `json:"stem"`
	Branch     string `json:"branch"`
	BranchIdx  int    `json:"branchIdx"`
	Element    string `json:"element"`
	LiuQin     string `json:"liuQin"`
	FlyRel     string `json:"flyRel"`     // 飞生伏 / 飞克伏 / 伏生飞 / 伏克飞 / 飞伏比和
	FlyRelDesc string `json:"flyRelDesc"`
}

type ChangedYaoInfo struct {
	IsYang         bool   `json:"isYang"`
	Stem           string `json:"stem"`
	Branch         string `json:"branch"`
	BranchIdx      int    `json:"branchIdx"`
	Element        string `json:"element"`
	LiuQin         string `json:"liuQin"`
	ChangeRelation string `json:"changeRelation"` // 回头生 / 回头克 / 化进神 / 化退神 / 化空 / 化墓 / 化绝 / 化合 / 化冲 / 比和 / 化泄
	ChangeTags     []string `json:"changeTags"`
}

type YaoLine struct {
	Pos           int             `json:"pos"`           // 1..6 (初爻..上爻)
	PosName       string          `json:"posName"`       // 初爻..上爻
	Code          YaoCode         `json:"code"`          // 6,7,8,9
	CodeLabel     string          `json:"codeLabel"`     // 老阳/少阳/少阴/老阴
	IsYang        bool            `json:"isYang"`
	IsMoving      bool            `json:"isMoving"`
	SixGod        string          `json:"sixGod"`
	Stem          string          `json:"stem"`
	Branch        string          `json:"branch"`
	BranchIdx     int             `json:"branchIdx"`
	Element       string          `json:"element"`
	LiuQin        string          `json:"liuQin"`
	IsShi         bool            `json:"isShi"`
	IsYing        bool            `json:"isYing"`
	FuShen        *FuShenInfo     `json:"fuShen,omitempty"`
	Changed       *ChangedYaoInfo `json:"changed,omitempty"`
	StatusBadges  []string        `json:"statusBadges"`
	MonthRel      string          `json:"monthRel"`
	DayRel        string          `json:"dayRel"`
	TwelveStage   string          `json:"twelveStage"`   // 十二长生(按日辰地支或五行论)
	IsVoid        bool            `json:"isVoid"`        // 旬空
	VoidType      string          `json:"voidType"`      // 真空 / 假空 / ""
	IsMonthBroken bool            `json:"isMonthBroken"` // 月破
	IsDayBroken   bool            `json:"isDayBroken"`   // 日破
	IsHiddenMove  bool            `json:"isHiddenMove"`  // 暗动
	InDayTomb     bool            `json:"inDayTomb"`     // 入日墓
	StrengthLevel string          `json:"strengthLevel"` // 旺 / 相 / 休 / 囚 / 死
}

type HexagramSummary struct {
	Key           string   `json:"key"`
	Name          string   `json:"name"`
	PalaceName    string   `json:"palaceName"`
	PalaceElement string   `json:"palaceElement"`
	Generation    string   `json:"generation"`
	UpperName     string   `json:"upperName"`
	UpperNature   string   `json:"upperNature"`
	UpperSymbol   string   `json:"upperSymbol"`
	LowerName     string   `json:"lowerName"`
	LowerNature   string   `json:"lowerNature"`
	LowerSymbol   string   `json:"lowerSymbol"`
	ShiPos        int      `json:"shiPos"`
	YingPos       int      `json:"yingPos"`
	Attributes    []string `json:"attributes"` // 六冲卦 / 六合卦 / 游魂卦 / 归魂卦 / 本宫纯卦
}

type EvolutionFrame struct {
	StepName    string  `json:"stepName"`
	HexName     string  `json:"hexName"`
	Lines       [6]bool `json:"lines"`      // bottom to top: true=阳(长横), false=阴(两短横)
	FlippedPos  int     `json:"flippedPos"` // 0 for base palace pure hex, else 1..6
	ShiPos      int     `json:"shiPos"`
	YingPos     int     `json:"yingPos"`
	Reason      string  `json:"reason"`
}

type DivinationChart struct {
	DateInfo        calendar.DateInfo  `json:"dateInfo"`
	Gender          string             `json:"gender"`
	Question        string             `json:"question"`
	HasMoving       bool               `json:"hasMoving"`
	MovingPositions []int              `json:"movingPositions"`
	MainHex         HexagramSummary    `json:"mainHex"`
	ChangedHex      *HexagramSummary   `json:"changedHex,omitempty"`
	Lines           []YaoLine          `json:"lines"` // index 0 = 初爻 (pos 1) .. index 5 = 上爻 (pos 6)
	ShiExplain      string             `json:"shiExplain"`
	YingExplain     string             `json:"yingExplain"`
	PalaceEvolution []EvolutionFrame   `json:"palaceEvolution"`
}

var posNames = [6]string{"初爻", "二爻", "三爻", "四爻", "五爻", "上爻"}

func buildKey(yangs [6]bool) string {
	b := make([]byte, 6)
	for i := 0; i < 6; i++ {
		if yangs[i] {
			b[i] = '1'
		} else {
			b[i] = '0'
		}
	}
	return string(b)
}

func buildHexSummary(key string) HexagramSummary {
	lower := Trigrams[key[:3]]
	upper := Trigrams[key[3:]]
	meta := palaceTable[key]
	name := hexagramNames[key]
	var attrs []string
	if sixClashSet[name] {
		attrs = append(attrs, "六冲卦")
	}
	if sixCombineSet[name] {
		attrs = append(attrs, "六合卦")
	}
	if meta.Generation == "游魂" {
		attrs = append(attrs, "游魂卦")
	} else if meta.Generation == "归魂" {
		attrs = append(attrs, "归魂卦")
	} else if meta.Generation == "本宫" {
		attrs = append(attrs, "八纯卦")
	}
	return HexagramSummary{
		Key:           key,
		Name:          name,
		PalaceName:    meta.PalaceName,
		PalaceElement: meta.PalaceElement,
		Generation:    meta.Generation,
		UpperName:     upper.Name,
		UpperNature:   upper.Nature,
		UpperSymbol:   upper.Symbol,
		LowerName:     lower.Name,
		LowerNature:   lower.Nature,
		LowerSymbol:   lower.Symbol,
		ShiPos:        meta.ShiPos,
		YingPos:       meta.YingPos,
		Attributes:    attrs,
	}
}

func naJiaForKey(key string) ([6]string, [6]int) {
	lower := Trigrams[key[:3]]
	upper := Trigrams[key[3:]]
	var stems [6]string
	var branches [6]int
	for i := 0; i < 3; i++ {
		stems[i] = lower.InnerStems[i]
		branches[i] = lower.InnerBr[i]
		stems[i+3] = upper.OuterStems[i]
		branches[i+3] = upper.OuterBr[i]
	}
	return stems, branches
}

// Cast builds the full Liu Yao chart from 6 manually chosen YaoCodes (bottom to top).
func Cast(codes [6]YaoCode, dateInfo calendar.DateInfo, gender, question string) (*DivinationChart, error) {
	var mainYangs, changedYangs [6]bool
	var moving []int
	for i, c := range codes {
		if c < 6 || c > 9 {
			return nil, fmt.Errorf("invalid yao code at line %d: %d", i+1, c)
		}
		mainYangs[i] = c.IsYang()
		changedYangs[i] = c.ChangedIsYang()
		if c.IsMoving() {
			moving = append(moving, i+1)
		}
	}

	mainKey := buildKey(mainYangs)
	mainHex := buildHexSummary(mainKey)
	mainStems, mainBranches := naJiaForKey(mainKey)
	sixGods := SixGodsForDayStem(dateInfo.Day.StemIdx)

	var changedHex *HexagramSummary
	var chStems [6]string
	var chBranches [6]int
	hasMoving := len(moving) > 0
	if hasMoving {
		chKey := buildKey(changedYangs)
		ch := buildHexSummary(chKey)
		changedHex = &ch
		chStems, chBranches = naJiaForKey(chKey)
	}

	presentLQ := map[string]bool{}
	lines := make([]YaoLine, 6)
	for i := 0; i < 6; i++ {
		brIdx := mainBranches[i]
		elem := calendar.BranchElement[brIdx]
		lq := LiuQinOf(mainHex.PalaceElement, elem)
		presentLQ[lq] = true

		line := YaoLine{
			Pos:       i + 1,
			PosName:   posNames[i],
			Code:      codes[i],
			CodeLabel: codes[i].Label(),
			IsYang:    mainYangs[i],
			IsMoving:  codes[i].IsMoving(),
			SixGod:    sixGods[i],
			Stem:      mainStems[i],
			Branch:    calendar.Branches[brIdx],
			BranchIdx: brIdx,
			Element:   elem,
			LiuQin:    lq,
			IsShi:     i+1 == mainHex.ShiPos,
			IsYing:    i+1 == mainHex.YingPos,
		}

		if hasMoving {
			cbr := chBranches[i]
			celem := calendar.BranchElement[cbr]
			// 变卦六亲依然按本卦卦宫五行定
			clq := LiuQinOf(mainHex.PalaceElement, celem)
			line.Changed = &ChangedYaoInfo{
				IsYang:    changedYangs[i],
				Stem:      chStems[i],
				Branch:    calendar.Branches[cbr],
				BranchIdx: cbr,
				Element:   celem,
				LiuQin:    clq,
			}
		}

		lines[i] = line
	}

	// Attach FuShen (伏神) for missing LiuQin from the palace's pure hexagram.
	meta := palaceTable[mainKey]
	pureKey := meta.PalaceKey + meta.PalaceKey
	pureStems, pureBranches := naJiaForKey(pureKey)
	allLQ := []string{"父母", "兄弟", "官鬼", "妻财", "子孙"}
	for _, missingLQ := range allLQ {
		if presentLQ[missingLQ] {
			continue
		}
		for i := 0; i < 6; i++ {
			pElem := calendar.BranchElement[pureBranches[i]]
			pLQ := LiuQinOf(mainHex.PalaceElement, pElem)
			if pLQ == missingLQ {
				flyElem := lines[i].Element
				flyRel, flyDesc := describeFlyFu(flyElem, pElem)
				lines[i].FuShen = &FuShenInfo{
					Stem:       pureStems[i],
					Branch:     calendar.Branches[pureBranches[i]],
					BranchIdx:  pureBranches[i],
					Element:    pElem,
					LiuQin:     pLQ,
					FlyRel:     flyRel,
					FlyRelDesc: flyDesc,
				}
			}
		}
	}

	shiExplain := fmt.Sprintf("本卦属%s（%s），为「%s卦」，故世爻落在%s（%s%s%s），代表求测人自身状态。",
		mainHex.PalaceName, mainHex.PalaceElement, mainHex.Generation,
		posNames[mainHex.ShiPos-1], lines[mainHex.ShiPos-1].LiuQin, lines[mainHex.ShiPos-1].Branch, lines[mainHex.ShiPos-1].Element)
	yingExplain := fmt.Sprintf("应爻与世爻相隔两位，落在%s（%s%s%s），代表所问之事的外在环境、对方态度或事情本身走势。",
		posNames[mainHex.YingPos-1], lines[mainHex.YingPos-1].LiuQin, lines[mainHex.YingPos-1].Branch, lines[mainHex.YingPos-1].Element)

	evolution := buildPalaceEvolution(meta)

	return &DivinationChart{
		DateInfo:        dateInfo,
		Gender:          gender,
		Question:        question,
		HasMoving:       hasMoving,
		MovingPositions: moving,
		MainHex:         mainHex,
		ChangedHex:      changedHex,
		Lines:           lines,
		ShiExplain:      shiExplain,
		YingExplain:     yingExplain,
		PalaceEvolution: evolution,
	}, nil
}

func keyToBoolLines(key string) [6]bool {
	var out [6]bool
	for i := 0; i < 6 && i < len(key); i++ {
		out[i] = key[i] == '1'
	}
	return out
}

// buildPalaceEvolution returns the exact keyframe steps from the Palace's pure hexagram to the target hexagram.
func buildPalaceEvolution(meta PalaceMeta) []EvolutionFrame {
	baseKey := meta.PalaceKey + meta.PalaceKey
	cur := keyToBoolLines(baseKey)
	pureName := hexagramNames[baseKey]

	frames := []EvolutionFrame{
		{
			StepName:   "本宫纯卦",
			HexName:    pureName,
			Lines:      cur,
			FlippedPos: 0,
			ShiPos:     6,
			YingPos:    3,
			Reason:     fmt.Sprintf("从%s首卦《%s》出发（本宫纯卦世在六爻，应在三爻），逐爻翻变寻找当前本卦。", meta.PalaceName, pureName),
		},
	}

	type stepDef struct {
		genName string
		flipIdx int // 0..5
		shi     int
		ying    int
		reason  string
	}
	allSteps := []stepDef{
		{"一世卦", 0, 1, 4, "翻转初爻（阳变阴 / 阴变阳），得一世卦，世爻落初爻、应爻落四爻。"},
		{"二世卦", 1, 2, 5, "再翻二爻，得二世卦，世爻升至二爻、应爻在五爻。"},
		{"三世卦", 2, 3, 6, "再翻三爻，得三世卦，世爻升至三爻、应爻在上爻。"},
		{"四世卦", 3, 4, 1, "再翻四爻，得四世卦，世爻升至四爻、应爻回初爻。"},
		{"五世卦", 4, 5, 2, "再翻五爻，得五世卦，世爻升至五爻、应爻在二爻。"},
		{"游魂卦", 3, 4, 1, "五世之后不可变上爻（宗庙不变），转而回翻四爻，成「游魂卦」，世退回四爻、应在初爻。"},
		{"归魂卦", -1, 3, 6, "游魂之后内卦三爻（初二三爻）同时复归本宫原象，成「归魂卦」，世落三爻、应在上爻。"},
	}

	targetOrder := map[string]int{
		"本宫": 0, "一世": 1, "二世": 2, "三世": 3, "四世": 4, "五世": 5, "游魂": 6, "归魂": 7,
	}[meta.Generation]

	for i := 0; i < targetOrder; i++ {
		sd := allSteps[i]
		if sd.flipIdx >= 0 {
			cur[sd.flipIdx] = !cur[sd.flipIdx]
		} else {
			// 归魂: restore bottom 3 lines to pure palace trigram
			pure := keyToBoolLines(baseKey)
			cur[0], cur[1], cur[2] = pure[0], pure[1], pure[2]
		}
		k := buildKey(cur)
		fPos := sd.flipIdx + 1
		if sd.flipIdx < 0 {
			fPos = 123 // special marker: inner trigram restored
		}
		frames = append(frames, EvolutionFrame{
			StepName:   sd.genName,
			HexName:    hexagramNames[k],
			Lines:      cur,
			FlippedPos: fPos,
			ShiPos:     sd.shi,
			YingPos:    sd.ying,
			Reason:     fmt.Sprintf("演化为《%s》：%s", hexagramNames[k], sd.reason),
		})
	}
	return frames
}

func describeFlyFu(flyElem, fuElem string) (string, string) {
	if flyElem == fuElem {
		return "飞伏比和", "飞神与伏神五行相同，相互帮扶，伏神较易透出发挥作用"
	}
	if ElementGenerates(flyElem, fuElem) {
		return "飞来生伏", "飞神生助伏神（长生之象），伏神得助，逢旺相或冲飞时易引出"
	}
	if ElementControls(flyElem, fuElem) {
		return "飞来克伏", "飞神压制克制伏神，伏神受阻难以显露，需待冲克飞神或伏神临值之时"
	}
	if ElementGenerates(fuElem, flyElem) {
		return "伏去生飞", "伏神泄气去生飞神，自身力量被消耗，表现偏弱"
	}
	return "伏去克飞", "伏神反克飞神（出暴之象），若伏神旺相则能冲破阻隔而出"
}
