package calendar

import (
	"time"

	"github.com/golang-module/carbon/v2"
)

// LunarDate represents a Vietnamese lunar calendar date
type LunarDate struct {
	Year        int
	Month       int
	Day         int
	IsLeapMonth bool
	Animal      string // Vietnamese zodiac animal
	Stem        string // Vietnamese heavenly stem
	Branch      string // Vietnamese earthly branch
	CanChi      string // Combined stem-branch (e.g., "Ất Tỵ")
}

// DayCanChi represents the Can Chi for a specific day
type DayCanChi struct {
	Stem      string // Heavenly stem (Thiên can)
	Branch    string // Earthly branch (Địa chi)
	CanChi    string // Combined (e.g., "Giáp Tý")
	StemIndex int    // 0-9
	BranchIndex int  // 0-11
}

// NguHanh represents the Five Elements info
type NguHanh struct {
	Element   string // Mộc, Hỏa, Thổ, Kim, Thủy
	YinYang   string // Âm or Dương
	Symbol    string // Emoji symbol
}

// HoangDao represents auspicious/inauspicious day info
type HoangDao struct {
	IsHoangDao bool   // true = Hoàng đạo (auspicious), false = Hắc đạo
	Name       string // Name of the day type
	Quality    string // Tốt/Xấu
}

// Vietnamese zodiac animals (Chi - 12 con giáp)
var vnAnimals = []string{
	"Tý",   // Rat
	"Sửu",  // Ox
	"Dần",  // Tiger
	"Mão",  // Cat (Vietnamese uses Cat instead of Rabbit)
	"Thìn", // Dragon
	"Tỵ",   // Snake
	"Ngọ",  // Horse
	"Mùi",  // Goat
	"Thân", // Monkey
	"Dậu",  // Rooster
	"Tuất", // Dog
	"Hợi",  // Pig
}

// Vietnamese heavenly stems (Can - Thiên can)
var vnStems = []string{
	"Giáp", // Wood+
	"Ất",   // Wood-
	"Bính", // Fire+
	"Đinh", // Fire-
	"Mậu",  // Earth+
	"Kỷ",   // Earth-
	"Canh", // Metal+
	"Tân",  // Metal-
	"Nhâm", // Water+
	"Quý",  // Water-
}

// GetLunarDate converts a Gregorian date to Vietnamese lunar date
func GetLunarDate(t time.Time) LunarDate {
	c := carbon.CreateFromStdTime(t)
	lunar := c.Lunar()

	year := lunar.Year()
	month := lunar.Month()
	day := lunar.Day()
	isLeapMonth := lunar.IsLeapMonth()

	// Calculate Vietnamese Can Chi
	stem := vnStems[(year-4)%10]
	branch := vnAnimals[(year-4)%12]
	canChi := stem + " " + branch

	return LunarDate{
		Year:        year,
		Month:       month,
		Day:         day,
		IsLeapMonth: isLeapMonth,
		Animal:      branch,
		Stem:        stem,
		Branch:      branch,
		CanChi:      canChi,
	}
}

// GetMonthName returns Vietnamese month name
func GetMonthName(month int, isLeapMonth bool) string {
	monthNames := []string{
		"", "Giêng", "Hai", "Ba", "Tư", "Năm", "Sáu",
		"Bảy", "Tám", "Chín", "Mười", "Một", "Chạp",
	}
	name := "Tháng " + monthNames[month]
	if isLeapMonth {
		name += " Nhuận"
	}
	return name
}

// GetDayName returns Vietnamese day name (for special days)
func GetDayName(day int) string {
	if day == 1 {
		return "Mùng 1"
	} else if day == 15 {
		return "Rằm"
	} else if day == 30 {
		return "Ba mươi"
	}
	return ""
}

// Vietnamese Five Elements (Ngũ Hành)
var vnElements = []string{"Mộc", "Hỏa", "Thổ", "Kim", "Thủy"}
var elementSymbols = []string{"🌳", "🔥", "�ite", "🪙", "💧"}

// Hoàng Đạo names (6 auspicious)
var hoangDaoNames = []string{"Thanh Long", "Minh Đường", "Kim Quỹ", "Thiên Đức", "Ngọc Đường", "Tư Mệnh"}

// Hắc Đạo names (6 inauspicious)
var hacDaoNames = []string{"Thiên Hình", "Chu Tước", "Bạch Hổ", "Thiên Lao", "Huyền Vũ", "Câu Trần"}

// The 12-position cycle alternating Hoàng Đạo and Hắc Đạo
// Position 0=Thanh Long(HD), 1=Minh Đường(HD), 2=Thiên Hình(Hac), 3=Chu Tước(Hac)...
var dayTypeNames = []string{
	"Thanh Long", "Minh Đường", "Thiên Hình", "Chu Tước",
	"Kim Quỹ", "Thiên Đức", "Bạch Hổ", "Thiên Lao",
	"Ngọc Đường", "Tư Mệnh", "Huyền Vũ", "Câu Trần",
}
var dayTypeIsHoangDao = []bool{
	true, true, false, false,
	true, true, false, false,
	true, true, false, false,
}

// Starting branch index for each lunar month (1-12)
// This determines which earthly branch starts as Thanh Long for that month
var monthStartBranch = []int{0, 0, 2, 4, 6, 8, 10, 0, 2, 4, 6, 8, 10}

// GetDayCanChi calculates the Can Chi for a specific day
func GetDayCanChi(t time.Time) DayCanChi {
	// Reference: Jan 1, 2000 = Mậu Ngọ (Stem 4, Branch 6)
	// Normalize both dates to UTC to avoid timezone issues
	refDate := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	targetDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	refStem := 4  // Mậu
	refBranch := 6 // Ngọ

	days := int(targetDate.Sub(refDate).Hours() / 24)

	stemIndex := ((days % 10) + refStem + 10) % 10
	branchIndex := ((days % 12) + refBranch + 12) % 12

	return DayCanChi{
		Stem:        vnStems[stemIndex],
		Branch:      vnAnimals[branchIndex],
		CanChi:      vnStems[stemIndex] + " " + vnAnimals[branchIndex],
		StemIndex:   stemIndex,
		BranchIndex: branchIndex,
	}
}

// GetNguHanh returns the Five Elements info for a day based on its Can Chi
func GetNguHanh(dayCanChi DayCanChi) NguHanh {
	// Element based on Heavenly Stem
	// Giáp,Ất(0,1)=Mộc, Bính,Đinh(2,3)=Hỏa, Mậu,Kỷ(4,5)=Thổ, Canh,Tân(6,7)=Kim, Nhâm,Quý(8,9)=Thủy
	elementIndex := dayCanChi.StemIndex / 2

	elements := []string{"Mộc", "Hỏa", "Thổ", "Kim", "Thủy"}
	symbols := []string{"🌳", "🔥", "🌍", "🪙", "💧"}

	// Yin/Yang based on stem index (even=Yang, odd=Yin)
	yinYang := "Dương"
	if dayCanChi.StemIndex%2 == 1 {
		yinYang = "Âm"
	}

	return NguHanh{
		Element: elements[elementIndex],
		YinYang: yinYang,
		Symbol:  symbols[elementIndex],
	}
}

// GetHoangDao returns whether a day is Hoàng Đạo (auspicious) or Hắc Đạo
func GetHoangDao(lunarMonth int, dayCanChi DayCanChi) HoangDao {
	// Get the starting branch for this lunar month
	startBranch := monthStartBranch[lunarMonth]

	// Calculate position in the 12-day cycle
	// The cycle position is based on the day's earthly branch relative to the month's start
	position := (dayCanChi.BranchIndex - startBranch + 12) % 12

	isHoangDao := dayTypeIsHoangDao[position]
	name := dayTypeNames[position]

	quality := "Xấu"
	if isHoangDao {
		quality = "Tốt"
	}

	return HoangDao{
		IsHoangDao: isHoangDao,
		Name:       name,
		Quality:    quality,
	}
}

// GioHoangDao represents an auspicious hour
type GioHoangDao struct {
	Branch    string // Tý, Sửu, etc.
	TimeRange string // e.g., "23h-1h"
}

// Hour time ranges for each earthly branch
var hourTimeRanges = []string{
	"23h-1h",  // Tý
	"1h-3h",   // Sửu
	"3h-5h",   // Dần
	"5h-7h",   // Mão
	"7h-9h",   // Thìn
	"9h-11h",  // Tỵ
	"11h-13h", // Ngọ
	"13h-15h", // Mùi
	"15h-17h", // Thân
	"17h-19h", // Dậu
	"19h-21h", // Tuất
	"21h-23h", // Hợi
}

// GetGioHoangDao returns the 6 auspicious hours for a given day
func GetGioHoangDao(dayCanChi DayCanChi) []GioHoangDao {
	// Hoàng Đạo hour positions based on day's earthly branch
	// The pattern: positions 0, 1, 4, 5, 8, 9 relative to starting branch
	hoangDaoOffsets := []int{0, 1, 4, 5, 8, 9}

	// Starting hour branch for each day branch
	// Day Tý starts with Tý hour as Thanh Long (Hoàng Đạo)
	// Day Sửu starts with Sửu hour, etc.
	startBranch := dayCanChi.BranchIndex

	result := make([]GioHoangDao, 6)
	for i, offset := range hoangDaoOffsets {
		hourBranch := (startBranch + offset) % 12
		result[i] = GioHoangDao{
			Branch:    vnAnimals[hourBranch],
			TimeRange: hourTimeRanges[hourBranch],
		}
	}

	return result
}
