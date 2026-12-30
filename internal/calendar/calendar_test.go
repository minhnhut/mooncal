package calendar

import (
	"strings"
	"testing"
	"time"

	lunargo "github.com/6tail/lunar-go/calendar"
)

func date(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 12, 0, 0, 0, time.UTC)
}

func TestGetLunarDate(t *testing.T) {
	tests := []struct {
		name             string
		date             time.Time
		year, month, day int
		leap             bool
	}{
		{"Tết 1985, a month before China", date(1985, 1, 21), 1985, 1, 1, false},
		{"Tết 2007, a day before China", date(2007, 2, 17), 2007, 1, 1, false},
		{"Tết 2024", date(2024, 2, 10), 2024, 1, 1, false},
		{"Tết 2025", date(2025, 1, 29), 2025, 1, 1, false},
		{"Tết 2026", date(2026, 2, 17), 2026, 1, 1, false},
		{"Tết 2030, a day before China", date(2030, 2, 2), 2030, 1, 1, false},
		{"last day of the lunar year", date(2026, 2, 16), 2025, 12, 29, false},
		{"leap month 6 of 2025", date(2025, 7, 25), 2025, 6, 1, true},
		{"2033 has no leap month 7", date(2033, 8, 25), 2033, 8, 1, false},
		{"2033 has a leap month 11", date(2033, 12, 22), 2033, 11, 1, true},
		{"Rằm tháng Một 2026", date(2026, 12, 23), 2026, 11, 15, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetLunarDate(tt.date)
			if got.Year != tt.year || got.Month != tt.month || got.Day != tt.day || got.IsLeapMonth != tt.leap {
				t.Errorf("got %d/%d/%d leap=%v, want %d/%d/%d leap=%v",
					got.Day, got.Month, got.Year, got.IsLeapMonth, tt.day, tt.month, tt.year, tt.leap)
			}
		})
	}
}

// Every day must follow the previous one: the next day of the same month, or day
// 1 of a new month after 29 or 30 days.
func TestLunarDatesAreContinuous(t *testing.T) {
	prev := GetLunarDate(date(1899, 12, 31))
	for d := date(1900, 1, 1); d.Year() <= 2100; d = d.AddDate(0, 0, 1) {
		cur := GetLunarDate(d)
		sameMonth := cur.Month == prev.Month && cur.IsLeapMonth == prev.IsLeapMonth && cur.Year == prev.Year
		nextMonth := cur.Year*12+cur.Month == prev.Year*12+prev.Month+1 && !cur.IsLeapMonth
		leapMonth := cur.Year == prev.Year && cur.Month == prev.Month && cur.IsLeapMonth && !prev.IsLeapMonth
		ok := (sameMonth && cur.Day == prev.Day+1) ||
			((nextMonth || leapMonth) && cur.Day == 1 && (prev.Day == 29 || prev.Day == 30))
		if !ok {
			t.Fatalf("%s: %+v follows %+v", d.Format("2006-01-02"), cur, prev)
		}
		prev = cur
	}
}

func TestGetMonthCanChi(t *testing.T) {
	tests := []struct {
		year, month int
		want        string
	}{
		{2024, 1, "Bính Dần"},
		{2025, 1, "Mậu Dần"},
		{2025, 12, "Kỷ Sửu"},
		{2026, 11, "Canh Tý"},
	}
	for _, tt := range tests {
		if got := GetMonthCanChi(LunarDate{Year: tt.year, Month: tt.month}); got != tt.want {
			t.Errorf("month %d/%d: got %s, want %s", tt.month, tt.year, got, tt.want)
		}
	}
}

func branchIndex(t *testing.T, name string) int {
	t.Helper()
	for i, b := range vnAnimals {
		if b == name {
			return i
		}
	}
	t.Fatalf("unknown branch %q", name)
	return -1
}

func TestGioHoangDao(t *testing.T) {
	// The traditional table, by day branch
	want := map[string]string{
		"Tý Ngọ":    "Tý Sửu Mão Ngọ Thân Dậu",
		"Sửu Mùi":   "Dần Mão Tỵ Thân Tuất Hợi",
		"Dần Thân":  "Tý Sửu Thìn Tỵ Mùi Tuất",
		"Mão Dậu":   "Tý Dần Mão Ngọ Mùi Dậu",
		"Thìn Tuất": "Dần Thìn Tỵ Thân Dậu Hợi",
		"Tỵ Hợi":    "Sửu Thìn Ngọ Mùi Tuất Hợi",
	}
	for days, hours := range want {
		for _, day := range strings.Fields(days) {
			canChi := DayCanChi{BranchIndex: branchIndex(t, day)}

			var good []string
			seen := map[string]bool{}
			for _, h := range GetGioHoangDao(canChi) {
				good = append(good, h.Branch)
				seen[h.Branch] = true
			}
			if got := strings.Join(good, " "); got != hours {
				t.Errorf("day %s: got %s, want %s", day, got, hours)
			}
			for _, h := range GetGioHacDao(canChi) {
				if seen[h.Branch] {
					t.Errorf("day %s: hour %s is both Hoàng Đạo and Hắc Đạo", day, h.Branch)
				}
				seen[h.Branch] = true
			}
			if len(seen) != 12 {
				t.Errorf("day %s: %d hours listed, want 12", day, len(seen))
			}
		}
	}
}

func TestGetHoangDao(t *testing.T) {
	// The traditional table of auspicious days, by lunar month
	want := map[string][]int{
		"Tý Sửu Thìn Tỵ Mùi Tuất":   {1, 7},
		"Dần Mão Ngọ Mùi Dậu Tý":    {2, 8},
		"Thìn Tỵ Thân Dậu Hợi Dần":  {3, 9},
		"Ngọ Mùi Tuất Hợi Sửu Thìn": {4, 10},
		"Thân Dậu Tý Sửu Mão Ngọ":   {5, 11},
		"Tuất Hợi Dần Mão Tỵ Thân":  {6, 12},
	}
	for days, months := range want {
		for _, month := range months {
			for i, branch := range vnAnimals {
				isGood := false
				for _, d := range strings.Fields(days) {
					isGood = isGood || d == branch
				}
				if got := GetHoangDao(month, DayCanChi{BranchIndex: i}); got.IsHoangDao != isGood {
					t.Errorf("month %d, day %s: got %s (%v), want %v", month, branch, got.Name, got.IsHoangDao, isGood)
				}
			}
		}
	}
	if got := GetHoangDao(11, GetDayCanChi(date(2026, 12, 23))).Name; got != "Câu Trần" {
		t.Errorf("23/12/2026: got %s, want Câu Trần", got)
	}
}

func TestTaiThan(t *testing.T) {
	// The table printed in Vietnamese calendars, by day stem from Giáp to Quý
	want := []string{"Đông Nam", "Đông Nam", "Đông", "Đông", "Bắc", "Nam", "Tây Nam", "Tây Nam", "Tây", "Tây Bắc"}
	for stem, dir := range want {
		if got := GetDirectionInfo(DayCanChi{StemIndex: stem}).GodOfWealth; got != dir {
			t.Errorf("%s: got %s, want %s", vnStems[stem], got, dir)
		}
	}
}

func TestGetNapAm(t *testing.T) {
	// Compare the whole 60-day cycle with lunar-go's Chinese names
	elements := map[string]string{"金": "Kim", "木": "Mộc", "水": "Thủy", "火": "Hỏa", "土": "Thổ"}
	names := map[string]string{}
	for d, i := date(2026, 1, 1), 0; i < 60; d, i = d.AddDate(0, 0, 1), i+1 {
		canChi := GetDayCanChi(d)
		got := GetNapAm(canChi)
		chinese := lunargo.NewSolarFromYmd(d.Year(), int(d.Month()), d.Day()).GetLunar().GetDayNaYin()
		runes := []rune(chinese)
		if want := elements[string(runes[len(runes)-1])]; !strings.HasSuffix(got, " "+want) {
			t.Errorf("%s: got %s, want an element of %s (%s)", canChi.CanChi, got, want, chinese)
		}
		if prev, ok := names[chinese]; ok && prev != got {
			t.Errorf("%s: got %s, but the other %s day is %s", canChi.CanChi, got, chinese, prev)
		}
		names[chinese] = got
	}
	if len(names) != 30 {
		t.Errorf("got %d names, want 30", len(names))
	}
	if got := GetNapAm(GetDayCanChi(date(2026, 12, 23))); got != "Lộ Bàng Thổ" {
		t.Errorf("Tân Mùi: got %s, want Lộ Bàng Thổ", got)
	}
}

func TestLunarInfoIsVietnamese(t *testing.T) {
	for d := date(2026, 1, 1); d.Year() == 2026; d = d.AddDate(0, 0, 1) {
		info := GetLunarInfo(d)
		for _, list := range [][]string{info.Yi, info.Ji, info.JiShen, info.XiongSha} {
			for _, name := range list {
				if name == "" || strings.ContainsFunc(name, func(r rune) bool { return r >= 0x4e00 && r <= 0x9fff }) {
					t.Errorf("%s: untranslated name %q", d.Format("2006-01-02"), name)
				}
			}
		}
	}
}
