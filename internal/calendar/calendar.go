package calendar

import (
	"fmt"
	"math"
	"time"
)

var (
	Stems         = [10]string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}
	Branches      = [12]string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}
	StemElement   = [10]string{"木", "木", "火", "火", "土", "土", "金", "金", "水", "水"}
	BranchElement = [12]string{"水", "土", "木", "木", "土", "火", "火", "土", "金", "金", "土", "水"}
)

type Pillar struct {
	Stem       string `json:"stem"`
	Branch     string `json:"branch"`
	GanZhi     string `json:"ganZhi"`
	StemIdx    int    `json:"stemIdx"`
	BranchIdx  int    `json:"branchIdx"`
	Element    string `json:"element"`
}

type DateInfo struct {
	Timestamp     string   `json:"timestamp"`
	Timezone      string   `json:"timezone"`
	SolarDate     string   `json:"solarDate"`
	SolarTime     string   `json:"solarTime"`
	LunarText     string   `json:"lunarText"`
	SolarTermName string   `json:"solarTermName"`
	Year          Pillar   `json:"year"`
	Month         Pillar   `json:"month"`
	Day           Pillar   `json:"day"`
	Hour          Pillar   `json:"hour"`
	XunKong       []string `json:"xunKong"`
	XunKongIdx    []int    `json:"xunKongIdx"`
	XunName       string   `json:"xunName"`
}

// EastEightLocation returns Asia/Shanghai, falling back to fixed UTC+8 if tzdata is unavailable.
func EastEightLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("UTC+8", 8*3600)
	}
	return loc
}

func NowEastEight() time.Time {
	return time.Now().In(EastEightLocation())
}

func makePillar(stemIdx, branchIdx int) Pillar {
	s := ((stemIdx % 10) + 10) % 10
	b := ((branchIdx % 12) + 12) % 12
	return Pillar{
		Stem:      Stems[s],
		Branch:    Branches[b],
		GanZhi:    Stems[s] + Branches[b],
		StemIdx:   s,
		BranchIdx: b,
		Element:   BranchElement[b],
	}
}

// julianDayUTC computes Julian Day for a UTC time.
func julianDayUTC(t time.Time) float64 {
	u := t.UTC()
	y := float64(u.Year())
	m := float64(u.Month())
	d := float64(u.Day()) + (float64(u.Hour())+float64(u.Minute())/60.0+float64(u.Second())/3600.0)/24.0
	if m <= 2 {
		y -= 1
		m += 12
	}
	a := math.Floor(y / 100.0)
	b := 2 - a + math.Floor(a/4.0)
	return math.Floor(365.25*(y+4716)) + math.Floor(30.6001*(m+1)) + d + b - 1524.5
}

// apparentSolarLongitude returns apparent geocentric ecliptic longitude of the Sun in degrees [0, 360).
func apparentSolarLongitude(jd float64) float64 {
	t := (jd - 2451545.0) / 36525.0
	l0 := 280.46646 + 36000.76983*t + 0.0003032*t*t
	m := 357.52911 + 35999.05029*t - 0.0001537*t*t
	mRad := m * math.Pi / 180.0
	c := (1.914602-0.004817*t-0.000014*t*t)*math.Sin(mRad) +
		(0.019993-0.000101*t)*math.Sin(2*mRad) +
		0.000289*math.Sin(3*mRad)
	trueLong := l0 + c
	omega := 125.04 - 1934.136*t
	lambda := trueLong - 0.00569 - 0.00478*math.Sin(omega*math.Pi/180.0)
	lambda = math.Mod(lambda, 360.0)
	if lambda < 0 {
		lambda += 360.0
	}
	return lambda
}

func angleDiff(a, b float64) float64 {
	d := math.Mod(a-b+540.0, 360.0) - 180.0
	return d
}

// findSolarTermUTC finds the exact UTC time when solar longitude equals targetDeg near approxUTC.
func findSolarTermUTC(approxUTC time.Time, targetDeg float64) time.Time {
	jd := julianDayUTC(approxUTC)
	for i := 0; i < 12; i++ {
		lon := apparentSolarLongitude(jd)
		diff := angleDiff(lon, targetDeg)
		if math.Abs(diff) < 1e-6 {
			break
		}
		jd -= diff * 365.2422 / 360.0
	}
	// Convert JD back to Unix seconds (JD 2440587.5 = 1970-01-01 00:00:00 UTC)
	unixSec := (jd - 2440587.5) * 86400.0
	return time.Unix(int64(math.Round(unixSec)), 0).UTC()
}

type jieDef struct {
	Name      string
	Deg       float64
	Month     time.Month
	ApproxDay int
	BranchIdx int // 月建地支索引: 寅=2..丑=1
	MonthOrd  int // 寅月=0..丑月=11
}

var twelveJie = []jieDef{
	{Name: "小寒", Deg: 285, Month: time.January, ApproxDay: 6, BranchIdx: 1, MonthOrd: 11},
	{Name: "立春", Deg: 315, Month: time.February, ApproxDay: 4, BranchIdx: 2, MonthOrd: 0},
	{Name: "惊蛰", Deg: 345, Month: time.March, ApproxDay: 6, BranchIdx: 3, MonthOrd: 1},
	{Name: "清明", Deg: 15, Month: time.April, ApproxDay: 5, BranchIdx: 4, MonthOrd: 2},
	{Name: "立夏", Deg: 45, Month: time.May, ApproxDay: 5, BranchIdx: 5, MonthOrd: 3},
	{Name: "芒种", Deg: 75, Month: time.June, ApproxDay: 6, BranchIdx: 6, MonthOrd: 4},
	{Name: "小暑", Deg: 105, Month: time.July, ApproxDay: 7, BranchIdx: 7, MonthOrd: 5},
	{Name: "立秋", Deg: 135, Month: time.August, ApproxDay: 7, BranchIdx: 8, MonthOrd: 6},
	{Name: "白露", Deg: 165, Month: time.September, ApproxDay: 8, BranchIdx: 9, MonthOrd: 7},
	{Name: "寒露", Deg: 195, Month: time.October, ApproxDay: 8, BranchIdx: 10, MonthOrd: 8},
	{Name: "立冬", Deg: 225, Month: time.November, ApproxDay: 7, BranchIdx: 11, MonthOrd: 9},
	{Name: "大雪", Deg: 255, Month: time.December, ApproxDay: 7, BranchIdx: 0, MonthOrd: 10},
}

func computeJieTime(year int, j jieDef) time.Time {
	approx := time.Date(year, j.Month, j.ApproxDay, 12, 0, 0, 0, time.UTC)
	return findSolarTermUTC(approx, j.Deg)
}

// ComputeDateInfo computes exact UTC+8 GanZhi pillars, solar-term Month Jian, and XunKong.
func ComputeDateInfo(t time.Time) DateInfo {
	loc := EastEightLocation()
	local := t.In(loc)
	utc := local.UTC()

	year := local.Year()
	liChun := computeJieTime(year, twelveJie[1])

	gzYear := year
	if utc.Before(liChun) {
		gzYear = year - 1
	}
	yearStem := ((gzYear - 4) % 10 + 10) % 10
	yearBranch := ((gzYear - 4) % 12 + 12) % 12
	yearPillar := makePillar(yearStem, yearBranch)

	// Determine current solar-term month (月建)
	var currentJie jieDef
	var currentJieTime time.Time
	found := false
	for i := len(twelveJie) - 1; i >= 0; i-- {
		jt := computeJieTime(year, twelveJie[i])
		if !utc.Before(jt) {
			currentJie = twelveJie[i]
			currentJieTime = jt
			found = true
			break
		}
	}
	if !found {
		// Before Xiaohan of current year -> DaXue of previous year (子月)
		currentJie = twelveJie[11]
		currentJieTime = computeJieTime(year-1, twelveJie[11])
	}

	// 五虎遁月干: 甲己丙作首(2), 乙庚戊为头(4), 丙辛寻庚起(6), 丁壬壬位流(8), 戊癸甲寅求(0)
	yinMonthStem := (yearStem%5*2 + 2) % 10
	monthStem := (yinMonthStem + currentJie.MonthOrd) % 10
	monthBranch := currentJie.BranchIdx
	monthPillar := makePillar(monthStem, monthBranch)

	// Day GanZhi: anchor 2024-01-01 = 甲子日 (index 0)
	// Handle 23:00-23:59 (晚子时) advancing day pillar per traditional 子初换日
	dayBase := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	if local.Hour() >= 23 {
		dayBase = dayBase.AddDate(0, 0, 1)
	}
	anchor := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
	daysDiff := int(math.Round(dayBase.Sub(anchor).Hours() / 24.0))
	dayIndex := ((daysDiff % 60) + 60) % 60
	dayStem := dayIndex % 10
	dayBranch := dayIndex % 12
	dayPillar := makePillar(dayStem, dayBranch)

	// Hour GanZhi (五鼠遁)
	hourBranch := ((local.Hour() + 1) / 2) % 12
	ziHourStem := (dayStem % 5) * 2
	hourStem := (ziHourStem + hourBranch) % 10
	hourPillar := makePillar(hourStem, hourBranch)

	// XunKong (日旬空)
	xunStartBranch := (dayBranch - dayStem + 12) % 12
	kong1 := (xunStartBranch + 10) % 12
	kong2 := (xunStartBranch + 11) % 12
	xunName := "甲" + Branches[xunStartBranch] + "旬"

	daysSinceJie := int(local.Sub(currentJieTime.In(loc)).Hours()/24.0) + 1
	if daysSinceJie < 1 {
		daysSinceJie = 1
	}
	solarTermLabel := fmt.Sprintf("%s后第%d日", currentJie.Name, daysSinceJie)

	lunarText := formatLunarDate(local.Year(), int(local.Month()), local.Day())

	return DateInfo{
		Timestamp:     local.Format(time.RFC3339),
		Timezone:      "UTC+8 (东八区)",
		SolarDate:     local.Format("2006年01月02日"),
		SolarTime:     local.Format("15:04:05"),
		LunarText:     lunarText,
		SolarTermName: solarTermLabel,
		Year:          yearPillar,
		Month:         monthPillar,
		Day:           dayPillar,
		Hour:          hourPillar,
		XunKong:       []string{Branches[kong1], Branches[kong2]},
		XunKongIdx:    []int{kong1, kong2},
		XunName:       xunName,
	}
}

// UpcomingDayLabel finds the nearest upcoming East-8 Gregorian date matching targetBranchIdx.
func UpcomingDayLabel(from time.Time, targetBranchIdx int) string {
	loc := EastEightLocation()
	local := from.In(loc)
	dayBase := time.Date(local.Year(), local.Month(), local.Day(), 12, 0, 0, 0, loc)
	if local.Hour() >= 23 {
		dayBase = dayBase.AddDate(0, 0, 1)
	}

	var firstDay time.Time
	var firstGZ string
	for offset := 0; offset < 12; offset++ {
		cand := dayBase.AddDate(0, 0, offset)
		info := ComputeDateInfo(cand)
		if info.Day.BranchIdx == targetBranchIdx {
			firstDay = cand
			firstGZ = info.Day.GanZhi
			if offset == 0 {
				nextCycle := cand.AddDate(0, 0, 12)
				return fmt.Sprintf("今日(%d月%d日·%s日) 或 %d月%d日",
					cand.Month(), cand.Day(), firstGZ, nextCycle.Month(), nextCycle.Day())
			}
			break
		}
	}
	return fmt.Sprintf("%d年%d月%d日(%s日)", firstDay.Year(), firstDay.Month(), firstDay.Day(), firstGZ)
}

// UpcomingMonthLabel finds the current or next solar-term month (节气月) matching targetBranchIdx.
func UpcomingMonthLabel(from time.Time, targetBranchIdx int) string {
	loc := EastEightLocation()
	utc := from.UTC()
	year := from.In(loc).Year()

	// Locate target jieDef index in twelveJie
	idx := -1
	for i, j := range twelveJie {
		if j.BranchIdx == targetBranchIdx {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ""
	}
	nextIdx := (idx + 1) % len(twelveJie)

	// Find the earliest [start, end) interval whose end > utc across year-1, year, year+1
	for _, y := range []int{year - 1, year, year + 1} {
		startUTC := computeJieTime(y, twelveJie[idx])
		endYear := y
		if nextIdx == 0 {
			endYear = y + 1
		}
		endUTC := computeJieTime(endYear, twelveJie[nextIdx])
		if endUTC.After(utc) {
			sLoc := startUTC.In(loc)
			eLoc := endUTC.In(loc).AddDate(0, 0, -1)
			prefix := ""
			if !utc.Before(startUTC) {
				prefix = "当月 "
			}
			return fmt.Sprintf("%s%d年%d月%d日～%d月%d日(%s月·%s起)",
				prefix, sLoc.Year(), sLoc.Month(), sLoc.Day(), eLoc.Month(), eLoc.Day(),
				Branches[targetBranchIdx], twelveJie[idx].Name)
		}
	}
	return ""
}

// Compact lunar table for 1900-2100 (standard 20-bit bitmask per year).
var lunarInfo = []uint32{
	0x04bd8, 0x04ae0, 0x0a570, 0x054d5, 0x0d260, 0x0d950, 0x16554, 0x056a0, 0x09ad0, 0x055d2,
	0x04ae0, 0x0a5b6, 0x0a4d0, 0x0d250, 0x1d255, 0x0b540, 0x0d6a0, 0x0ada2, 0x095b0, 0x14977,
	0x04970, 0x0a4b0, 0x0b4b5, 0x06a50, 0x06d40, 0x1ab54, 0x02b60, 0x09570, 0x052f2, 0x04970,
	0x06566, 0x0d4a0, 0x0ea50, 0x06e95, 0x05ad0, 0x02b60, 0x186e3, 0x092e0, 0x1c8d7, 0x0c950,
	0x0d4a0, 0x1d8a6, 0x0b550, 0x056a0, 0x1a5b4, 0x025d0, 0x092d0, 0x0d2b2, 0x0a950, 0x0b557,
	0x06ca0, 0x0b550, 0x15355, 0x04da0, 0x0a5b0, 0x14573, 0x052b0, 0x0a9a8, 0x0e950, 0x06aa0,
	0x0aea6, 0x0ab50, 0x04b60, 0x0aae4, 0x0a570, 0x05260, 0x0f263, 0x0d950, 0x05b57, 0x056a0,
	0x096d0, 0x04dd5, 0x04ad0, 0x0a4d0, 0x0d4d4, 0x0d250, 0x0d558, 0x0b540, 0x0b6a0, 0x195a6,
	0x095b0, 0x049b0, 0x0a974, 0x0a4b0, 0x0b27a, 0x06a50, 0x06d40, 0x0af46, 0x0ab60, 0x09570,
	0x04af5, 0x04970, 0x064b0, 0x074a3, 0x0ea50, 0x06b58, 0x05ac0, 0x0ab60, 0x096d5, 0x092e0,
	0x0c960, 0x0d954, 0x0d4a0, 0x0da50, 0x07552, 0x056a0, 0x0abb7, 0x025d0, 0x092d0, 0x0cab5,
	0x0a950, 0x0b4a0, 0x0baa4, 0x0ad50, 0x055d9, 0x04ba0, 0x0a5b0, 0x15176, 0x052b0, 0x0a930,
	0x07954, 0x06aa0, 0x0ad50, 0x05b52, 0x04b60, 0x0a6e6, 0x0a4e0, 0x0d260, 0x0ea65, 0x0d530,
	0x05aa0, 0x076a3, 0x096d0, 0x04afb, 0x04ad0, 0x0a4d0, 0x1d0b6, 0x0d250, 0x0d520, 0x0dd45,
	0x0b5a0, 0x056d0, 0x055b2, 0x049b0, 0x0a577, 0x0a4b0, 0x0aa50, 0x1b255, 0x06d20, 0x0ada0,
	0x14b63, 0x09370, 0x049f8, 0x04970, 0x064b0, 0x168a6, 0x0ea50, 0x06b20, 0x1a6c4, 0x0aae0,
	0x092e0, 0x0d2e3, 0x0c960, 0x0d557, 0x0d4a0, 0x0da50, 0x05d55, 0x056a0, 0x0a6d0, 0x055d4,
	0x052d0, 0x0a9b8, 0x0a950, 0x0b4a0, 0x0b6a6, 0x0ad50, 0x055a0, 0x0aba4, 0x0a5b0, 0x052b0,
	0x0b273, 0x06930, 0x07337, 0x06aa0, 0x0ad50, 0x14b55, 0x04b60, 0x0a570, 0x054e4, 0x0d160,
	0x0e968, 0x0d520, 0x0daa0, 0x16aa6, 0x056d0, 0x04ae0, 0x0a9d4, 0x0a2d0, 0x0d150, 0x0f252,
	0x0d520,
}

func lunarLeapMonth(y int) int {
	return int(lunarInfo[y-1900] & 0xf)
}

func lunarLeapDays(y int) int {
	if lunarLeapMonth(y) != 0 {
		if lunarInfo[y-1900]&0x10000 != 0 {
			return 30
		}
		return 29
	}
	return 0
}

func lunarMonthDays(y, m int) int {
	if lunarInfo[y-1900]&(0x10000>>uint(m)) != 0 {
		return 30
	}
	return 29
}

func lunarYearDays(y int) int {
	sum := 348
	for i := uint32(0x8000); i > 0x8; i >>= 1 {
		if lunarInfo[y-1900]&i != 0 {
			sum++
		}
	}
	return sum + lunarLeapDays(y)
}

var lunarMonthNames = []string{"", "正月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "冬月", "腊月"}
var lunarDayPrefix = []string{"初", "十", "廿", "三"}
var lunarDayNum = []string{"十", "一", "二", "三", "四", "五", "六", "七", "八", "九"}

func lunarDayName(d int) string {
	switch d {
	case 10:
		return "初十"
	case 20:
		return "二十"
	case 30:
		return "三十"
	default:
		return lunarDayPrefix[d/10] + lunarDayNum[d%10]
	}
}

func formatLunarDate(year, month, day int) string {
	if year < 1900 || year > 2099 {
		return ""
	}
	base := time.Date(1900, 1, 31, 0, 0, 0, 0, time.UTC)
	target := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	offset := int(target.Sub(base).Hours() / 24)
	if offset < 0 {
		return ""
	}
	ly := 1900
	for ly < 2100 {
		yd := lunarYearDays(ly)
		if offset < yd {
			break
		}
		offset -= yd
		ly++
	}
	leap := lunarLeapMonth(ly)
	isLeap := false
	lm := 1
	for lm <= 12 {
		var md int
		if leap > 0 && lm == leap+1 && !isLeap {
			lm--
			isLeap = true
			md = lunarLeapDays(ly)
		} else {
			md = lunarMonthDays(ly, lm)
		}
		if offset < md {
			break
		}
		offset -= md
		if isLeap && lm == leap {
			isLeap = false
		}
		lm++
	}
	ld := offset + 1
	prefix := ""
	if isLeap {
		prefix = "闰"
	}
	return fmt.Sprintf("农历%s%s%s", prefix, lunarMonthNames[lm], lunarDayName(ld))
}
