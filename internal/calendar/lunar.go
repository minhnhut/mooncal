package calendar

import (
	"time"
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

// GetLunarDate converts a Gregorian date to Vietnamese lunar date (UTC+7)
func GetLunarDate(t time.Time) LunarDate {
	year, month, day, isLeapMonth := solarToLunar(t.Year(), int(t.Month()), t.Day())

	// Calculate Vietnamese Can Chi
	stem := vnStems[mod(year-4, 10)]
	branch := vnAnimals[mod(year-4, 12)]

	return LunarDate{
		Year:        year,
		Month:       month,
		Day:         day,
		IsLeapMonth: isLeapMonth,
		Animal:      branch,
		Stem:        stem,
		Branch:      branch,
		CanChi:      stem + " " + branch,
	}
}

// GetMonthCanChi returns the Can Chi of a lunar month. Month 1 is always Dần,
// and its stem follows from the year stem (Giáp/Kỷ years start at Bính Dần).
// A leap month shares the Can Chi of the month it repeats.
func GetMonthCanChi(lunar LunarDate) string {
	yearStem := mod(lunar.Year-4, 10)
	stem := (yearStem%5*2 + 2 + lunar.Month - 1) % 10
	branch := (lunar.Month + 1) % 12
	return vnStems[stem] + " " + vnAnimals[branch]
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

// The 12 day/hour stars in their traditional order:
// 青龙 明堂 天刑 朱雀 金匮 天德 白虎 玉堂 天牢 玄武 司命 勾陈
var dayTypeNames = []string{
	"Thanh Long", "Minh Đường", "Thiên Hình", "Chu Tước",
	"Kim Quỹ", "Thiên Đức", "Bạch Hổ", "Ngọc Đường",
	"Thiên Lao", "Huyền Vũ", "Tư Mệnh", "Câu Trần",
}
var dayTypeIsHoangDao = []bool{
	true, true, false, false,
	true, true, false, true,
	false, false, true, false,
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

// napAmNames lists the 30 nạp âm (納音) elements. Each covers two consecutive
// days of the 60-day cycle, starting from Giáp Tý.
var napAmNames = []string{
	"Hải Trung Kim", "Lô Trung Hỏa", "Đại Lâm Mộc", "Lộ Bàng Thổ", "Kiếm Phong Kim",
	"Sơn Đầu Hỏa", "Giản Hạ Thủy", "Thành Đầu Thổ", "Bạch Lạp Kim", "Dương Liễu Mộc",
	"Tuyền Trung Thủy", "Ốc Thượng Thổ", "Tích Lịch Hỏa", "Tùng Bách Mộc", "Trường Lưu Thủy",
	"Sa Trung Kim", "Sơn Hạ Hỏa", "Bình Địa Mộc", "Bích Thượng Thổ", "Kim Bạch Kim",
	"Phú Đăng Hỏa", "Thiên Hà Thủy", "Đại Trạch Thổ", "Thoa Xuyến Kim", "Tang Đố Mộc",
	"Đại Khê Thủy", "Sa Trung Thổ", "Thiên Thượng Hỏa", "Thạch Lựu Mộc", "Đại Hải Thủy",
}

// GetNapAm returns the nạp âm element of a day, e.g. "Lộ Bàng Thổ" for Tân Mùi.
// Unlike GetNguHanh, it depends on the whole Can Chi pair, not just the stem.
func GetNapAm(dayCanChi DayCanChi) string {
	cycleIndex := mod(6*dayCanChi.StemIndex-5*dayCanChi.BranchIndex, 60)
	return napAmNames[cycleIndex/2]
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

// ClashInfo represents the clash animal and evil direction for a day
type ClashInfo struct {
	ClashAnimal   string // The animal that clashes with today
	ClashAnimalEN string // English name
	EvilDirection string // The evil direction (煞)
	EvilDirectionEN string
}

// DirectionInfo represents auspicious directions for the day (Hướng xuất hành)
type DirectionInfo struct {
	GodOfJoy       string // 喜神 Hỷ Thần direction
	GodOfJoyEN     string
	GodOfWealth    string // 財神 Tài Thần direction
	GodOfWealthEN  string
	GodOfHappiness string // 福神 Phúc Thần direction
	GodOfHappinessEN string
	EvilDir        string // 煞 Sát - direction to avoid
	EvilDirEN      string
}

// Vietnamese direction names
var vnDirections = map[string]string{
	"N":  "Bắc",
	"S":  "Nam",
	"E":  "Đông",
	"W":  "Tây",
	"NE": "Đông Bắc",
	"NW": "Tây Bắc",
	"SE": "Đông Nam",
	"SW": "Tây Nam",
}

// English animal names for the 12 branches
var enAnimals = []string{
	"Rat", "Ox", "Tiger", "Cat", "Dragon", "Snake",
	"Horse", "Goat", "Monkey", "Rooster", "Dog", "Pig",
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

// GetGioHoangDao returns the 6 auspicious hours for a given day, sorted by time (Tý first)
func GetGioHoangDao(dayCanChi DayCanChi) []GioHoangDao {
	return hoursByType(dayCanChi, true)
}

// GetGioHacDao returns the 6 inauspicious hours for a given day, sorted by time (Tý first)
func GetGioHacDao(dayCanChi DayCanChi) []GioHoangDao {
	return hoursByType(dayCanChi, false)
}

// hoursByType returns the day's Hoàng Đạo or Hắc Đạo hours in chronological order.
// The 12 stars run through the hours from Thanh Long, whose hour depends on the
// day branch: Tý/Ngọ → Thân, Sửu/Mùi → Tuất, Dần/Thân → Tý, Mão/Dậu → Dần,
// Thìn/Tuất → Thìn, Tỵ/Hợi → Ngọ.
func hoursByType(dayCanChi DayCanChi, isHoangDao bool) []GioHoangDao {
	thanhLongHour := (8 + 2*dayCanChi.BranchIndex) % 12

	result := make([]GioHoangDao, 0, 6)
	for hourBranch := range vnAnimals {
		position := (hourBranch - thanhLongHour + 12) % 12
		if dayTypeIsHoangDao[position] == isHoangDao {
			result = append(result, GioHoangDao{
				Branch:    vnAnimals[hourBranch],
				TimeRange: hourTimeRanges[hourBranch],
			})
		}
	}
	return result
}

// GetClashInfo returns the clash animal and evil direction for a day
func GetClashInfo(dayCanChi DayCanChi) ClashInfo {
	// Clash animal is the opposite branch (6 positions apart)
	clashIndex := (dayCanChi.BranchIndex + 6) % 12

	// Evil direction (煞) based on earthly branch groups
	// 巳(5), 酉(9), 丑(1) → East
	// 亥(11), 卯(3), 未(7) → West
	// 申(8), 子(0), 辰(4) → South
	// 寅(2), 午(6), 戌(10) → North
	var evilDir, evilDirEN string
	branch := dayCanChi.BranchIndex
	switch {
	case branch == 5 || branch == 9 || branch == 1: // Tỵ, Dậu, Sửu
		evilDir, evilDirEN = "Đông", "East"
	case branch == 11 || branch == 3 || branch == 7: // Hợi, Mão, Mùi
		evilDir, evilDirEN = "Tây", "West"
	case branch == 8 || branch == 0 || branch == 4: // Thân, Tý, Thìn
		evilDir, evilDirEN = "Nam", "South"
	case branch == 2 || branch == 6 || branch == 10: // Dần, Ngọ, Tuất
		evilDir, evilDirEN = "Bắc", "North"
	}

	return ClashInfo{
		ClashAnimal:     vnAnimals[clashIndex],
		ClashAnimalEN:   enAnimals[clashIndex],
		EvilDirection:   evilDir,
		EvilDirectionEN: evilDirEN,
	}
}

// GetDirectionInfo returns the auspicious directions for a day (Hướng xuất hành)
func GetDirectionInfo(dayCanChi DayCanChi) DirectionInfo {
	stem := dayCanChi.StemIndex
	branch := dayCanChi.BranchIndex

	// God of Joy (喜神) based on heavenly stem
	// 甲(0),己(5) → Northeast; 乙(1),庚(6) → Northwest
	// 丙(2),辛(7) → Southwest; 丁(3),壬(8) → South
	// 戊(4),癸(9) → Southeast
	var joyDir, joyDirEN string
	switch stem % 5 {
	case 0: // Giáp(0), Kỷ(5)
		joyDir, joyDirEN = "Đông Bắc", "Northeast"
	case 1: // Ất(1), Canh(6)
		joyDir, joyDirEN = "Tây Bắc", "Northwest"
	case 2: // Bính(2), Tân(7)
		joyDir, joyDirEN = "Tây Nam", "Southwest"
	case 3: // Đinh(3), Nhâm(8)
		joyDir, joyDirEN = "Nam", "South"
	case 4: // Mậu(4), Quý(9)
		joyDir, joyDirEN = "Đông Nam", "Southeast"
	}

	// God of Wealth (財神) based on heavenly stem, as printed in Vietnamese
	// calendars. Chinese almanacs use other tables (e.g. 庚辛 → East).
	wealthDirs := []struct{ vn, en string }{
		{"Đông Nam", "Southeast"}, // Giáp(0)
		{"Đông Nam", "Southeast"}, // Ất(1)
		{"Đông", "East"},          // Bính(2)
		{"Đông", "East"},          // Đinh(3)
		{"Bắc", "North"},          // Mậu(4)
		{"Nam", "South"},          // Kỷ(5)
		{"Tây Nam", "Southwest"},  // Canh(6)
		{"Tây Nam", "Southwest"},  // Tân(7)
		{"Tây", "West"},           // Nhâm(8)
		{"Tây Bắc", "Northwest"},  // Quý(9)
	}

	// God of Happiness (福神) based on heavenly stem - Traditional formula:
	// "甲己正北是福神，丙辛西北乾宫存。乙庚坤位戊癸艮，丁壬巽上妙追寻。"
	// 甲己→坎(N), 丙辛→乾(NW), 乙庚→坤(SW), 戊癸→艮(NE), 丁壬→巽(SE)
	happinessDirs := []struct{ vn, en string }{
		{"Bắc", "North"},          // Giáp(0) → 坎
		{"Tây Nam", "Southwest"},  // Ất(1) → 坤
		{"Tây Bắc", "Northwest"},  // Bính(2) → 乾
		{"Đông Nam", "Southeast"}, // Đinh(3) → 巽
		{"Đông Bắc", "Northeast"}, // Mậu(4) → 艮
		{"Bắc", "North"},          // Kỷ(5) → 坎
		{"Tây Nam", "Southwest"},  // Canh(6) → 坤
		{"Tây Bắc", "Northwest"},  // Tân(7) → 乾
		{"Đông Nam", "Southeast"}, // Nhâm(8) → 巽
		{"Đông Bắc", "Northeast"}, // Quý(9) → 艮
	}

	// Evil direction (煞) based on earthly branch groups
	// 申子辰(8,0,4)→南, 寅午戌(2,6,10)→北, 亥卯未(11,3,7)→西, 巳酉丑(5,9,1)→東
	var evilDir, evilDirEN string
	switch {
	case branch == 5 || branch == 9 || branch == 1: // Tỵ, Dậu, Sửu
		evilDir, evilDirEN = "Đông", "East"
	case branch == 11 || branch == 3 || branch == 7: // Hợi, Mão, Mùi
		evilDir, evilDirEN = "Tây", "West"
	case branch == 8 || branch == 0 || branch == 4: // Thân, Tý, Thìn
		evilDir, evilDirEN = "Nam", "South"
	case branch == 2 || branch == 6 || branch == 10: // Dần, Ngọ, Tuất
		evilDir, evilDirEN = "Bắc", "North"
	}

	return DirectionInfo{
		GodOfJoy:         joyDir,
		GodOfJoyEN:       joyDirEN,
		GodOfWealth:      wealthDirs[stem].vn,
		GodOfWealthEN:    wealthDirs[stem].en,
		GodOfHappiness:   happinessDirs[stem].vn,
		GodOfHappinessEN: happinessDirs[stem].en,
		EvilDir:          evilDir,
		EvilDirEN:        evilDirEN,
	}
}
