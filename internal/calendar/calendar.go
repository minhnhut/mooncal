package calendar

import (
	"time"
)

// DayInfo holds information about a single day
type DayInfo struct {
	Gregorian time.Time
	Lunar     LunarDate
	IsToday   bool
}

// MonthGrid represents a calendar month grid
type MonthGrid struct {
	Year      int
	Month     int
	LunarYear LunarDate // Lunar year info for the month header
	Days      [][]*DayInfo // 2D grid: weeks x days (nil for empty cells)
}

// GenerateMonthGrid creates a calendar grid for the specified month
// Week starts on Monday
func GenerateMonthGrid(year, month int) MonthGrid {
	today := time.Now()
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)

	// First day of the month
	firstDay := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)

	// Last day of the month
	lastDay := firstDay.AddDate(0, 1, -1)
	daysInMonth := lastDay.Day()

	// Get weekday of first day (Monday = 0, Sunday = 6)
	weekday := int(firstDay.Weekday())
	// Convert Sunday=0 to Monday-based (Monday=0, Tuesday=1, ..., Sunday=6)
	if weekday == 0 {
		weekday = 6 // Sunday
	} else {
		weekday = weekday - 1 // Shift everything else
	}

	// Calculate total cells needed
	totalCells := weekday + daysInMonth
	numWeeks := (totalCells + 6) / 7

	// Create the grid
	grid := make([][]*DayInfo, numWeeks)
	for i := range grid {
		grid[i] = make([]*DayInfo, 7)
	}

	// Fill in the days
	day := 1
	for week := 0; week < numWeeks; week++ {
		for dow := 0; dow < 7; dow++ {
			cellIndex := week*7 + dow
			if cellIndex >= weekday && day <= daysInMonth {
				date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
				lunar := GetLunarDate(date)
				isToday := date.Equal(todayDate)

				grid[week][dow] = &DayInfo{
					Gregorian: date,
					Lunar:     lunar,
					IsToday:   isToday,
				}
				day++
			}
		}
	}

	// Get lunar year info from middle of the month for header
	midMonth := time.Date(year, time.Month(month), 15, 0, 0, 0, 0, time.Local)
	lunarYear := GetLunarDate(midMonth)

	return MonthGrid{
		Year:      year,
		Month:     month,
		LunarYear: lunarYear,
		Days:      grid,
	}
}

// GenerateYearGrids creates grids for all 12 months of a year
func GenerateYearGrids(year int) []MonthGrid {
	grids := make([]MonthGrid, 12)
	for m := 1; m <= 12; m++ {
		grids[m-1] = GenerateMonthGrid(year, m)
	}
	return grids
}

// GenerateThreeMonths creates grids for previous, current, and next month
func GenerateThreeMonths(year, month int) []MonthGrid {
	grids := make([]MonthGrid, 3)

	// Previous month
	prevYear, prevMonth := year, month-1
	if prevMonth < 1 {
		prevMonth = 12
		prevYear--
	}
	grids[0] = GenerateMonthGrid(prevYear, prevMonth)

	// Current month
	grids[1] = GenerateMonthGrid(year, month)

	// Next month
	nextYear, nextMonth := year, month+1
	if nextMonth > 12 {
		nextMonth = 1
		nextYear++
	}
	grids[2] = GenerateMonthGrid(nextYear, nextMonth)

	return grids
}
