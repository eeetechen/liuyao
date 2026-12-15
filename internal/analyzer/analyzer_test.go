package analyzer_test

import (
	"testing"
	"time"

	"liuyao/internal/analyzer"
	"liuyao/internal/calendar"
	"liuyao/internal/liuyao"
)

func TestCalendarEastEight(t *testing.T) {
	loc := calendar.EastEightLocation()

	// 2024-01-01 12:00 UTC+8 must be 甲子日 (甲子旬空戌亥)
	d1 := calendar.ComputeDateInfo(time.Date(2024, 1, 1, 12, 0, 0, 0, loc))
	if d1.Day.GanZhi != "甲子" {
		t.Fatalf("expected 2024-01-01 day GanZhi 甲子, got %s", d1.Day.GanZhi)
	}
	if len(d1.XunKong) != 2 || d1.XunKong[0] != "戌" || d1.XunKong[1] != "亥" {
		t.Fatalf("expected 2024-01-01 xunkong 戌亥, got %v", d1.XunKong)
	}

	// 2026-12-15 12:00 UTC+8 is after 大雪 -> 丙午年 庚子月
	d2 := calendar.ComputeDateInfo(time.Date(2026, 12, 15, 12, 0, 0, 0, loc))
	if d2.Year.GanZhi != "丙午" {
		t.Fatalf("expected 2026-12-15 year 丙午, got %s", d2.Year.GanZhi)
	}
	if d2.Month.GanZhi != "庚子" {
		t.Fatalf("expected 2026-12-15 month 庚子, got %s", d2.Month.GanZhi)
	}
}

func TestAll64HexagramsAndAnalysis(t *testing.T) {
	loc := calendar.EastEightLocation()
	dateInfo := calendar.ComputeDateInfo(time.Date(2026, 12, 15, 12, 0, 0, 0, loc))

	// Check all 64 static combinations map to valid names and palaces
	seen := map[string]bool{}
	for mask := 0; mask < 64; mask++ {
		var codes [6]liuyao.YaoCode
		for i := 0; i < 6; i++ {
			if (mask>>uint(i))&1 == 1 {
				codes[i] = liuyao.YoungYang
			} else {
				codes[i] = liuyao.YoungYin
			}
		}
		chart, err := liuyao.Cast(codes, dateInfo, "男", "测试")
		if err != nil {
			t.Fatalf("cast failed for mask %d: %v", mask, err)
		}
		if chart.MainHex.Name == "" || chart.MainHex.PalaceName == "" {
			t.Fatalf("missing hexagram metadata for mask %d: %+v", mask, chart.MainHex)
		}
		seen[chart.MainHex.Name] = true
	}
	if len(seen) != 64 {
		t.Fatalf("expected 64 distinct hexagram names, got %d", len(seen))
	}

	// Test a moving hexagram with full enrichment + analysis timeline + YingQi
	// 天地否 (下坤000 上乾111) with line 1 老阴(6) and line 4 老阳(9)
	codes := [6]liuyao.YaoCode{6, 8, 8, 9, 7, 7}
	chart, err := liuyao.Cast(codes, dateInfo, "男", "投资是否盈利")
	if err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	if chart.MainHex.Name != "天地否" {
		t.Fatalf("expected 天地否, got %s", chart.MainHex.Name)
	}
	if chart.MainHex.ShiPos != 3 || chart.MainHex.YingPos != 6 {
		t.Fatalf("expected 天地否 Shi=3 Ying=6, got Shi=%d Ying=%d", chart.MainHex.ShiPos, chart.MainHex.YingPos)
	}
	relations := analyzer.EnrichAndAnalyzeBase(chart)
	if len(relations) == 0 {
		t.Fatalf("expected non-empty relations for moving 天地否")
	}
	res, err := analyzer.Analyze(chart, relations, "妻财")
	if err != nil {
		t.Fatalf("analyze failed: %v", err)
	}
	if len(res.Timeline) < 3 {
		t.Fatalf("expected multi-step animation timeline, got %d steps", len(res.Timeline))
	}
	if res.Verdict.Grade == "" || res.YingQiShort == "" || res.DeepSeekPrompt == "" {
		t.Fatalf("incomplete analysis result: %+v", res)
	}
}
