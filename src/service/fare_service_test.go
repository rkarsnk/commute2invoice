package service_test

import (
	"testing"
	"time"

	"github.com/rkarsnk/commute2invoice/src/models"
	"github.com/rkarsnk/commute2invoice/src/service"
)

func TestTodayInTokyoUsesJapanDate(t *testing.T) {
	// UTC 15:00 は日本時間の翌日 00:00
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	if got := service.TodayInTokyo(now); got != "2026-12-12" {
		t.Fatalf("TodayInTokyo() = %q, want 2026-12-12", got)
	}
	now = time.Date(2026, 12, 11, 14, 59, 59, 0, time.UTC)
	if got := service.TodayInTokyo(now); got != "2026-12-11" {
		t.Fatalf("TodayInTokyo() = %q, want 2026-12-11", got)
	}
}

func TestGroupFareEvidenceByStatus(t *testing.T) {
	date := func(s string) *string { return &s }
	fares := []*models.FareEvidence{
		{ID: 1, ValidFrom: "2025-01-01", ValidUntil: date("2026-12-11")}, // 昨日終了 → 終了
		{ID: 2, ValidFrom: "2026-04-01", ValidUntil: nil},                // 終了日なし → 有効
		{ID: 3, ValidFrom: "2026-01-01", ValidUntil: date("2026-12-12")}, // 今日終了 → 有効
		{ID: 4, ValidFrom: "2024-04-01", ValidUntil: date("2025-03-31")}, // 終了
		{ID: 5, ValidFrom: "2026-04-01", ValidUntil: date("2027-03-31")}, // 将来終了 → 有効（ID 2 と同じ開始日）
		{ID: 6, ValidFrom: "2027-01-01", ValidUntil: nil},                // 未来開始 → 有効
	}

	active, ended := service.GroupFareEvidenceByStatus(fares, "2026-12-12")

	assertIDs(t, "active", active, []int{6, 5, 2, 3})
	assertIDs(t, "ended", ended, []int{1, 4})
}

func TestGroupFareEvidenceByStatusReturnsEmptySlices(t *testing.T) {
	active, ended := service.GroupFareEvidenceByStatus(nil, "2026-12-12")
	if active == nil || ended == nil {
		t.Fatalf("expected non-nil empty slices so JSON encodes as [], got active=%v ended=%v", active, ended)
	}
}

func assertIDs(t *testing.T, name string, fares []*models.FareEvidence, want []int) {
	t.Helper()
	got := make([]int, len(fares))
	for i, fare := range fares {
		got[i] = fare.ID
	}
	if len(got) != len(want) {
		t.Fatalf("%s IDs = %v, want %v", name, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s IDs = %v, want %v", name, got, want)
		}
	}
}
