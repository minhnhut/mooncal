package display

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/minhnhut/mooncal/internal/calendar"
)

// Vietnamese day names (Monday first)
var dayNames = []string{"T2", "T3", "T4", "T5", "T6", "T7", "CN"}

// Vietnamese month names
var monthNames = []string{
	"", "Tháng 1", "Tháng 2", "Tháng 3", "Tháng 4", "Tháng 5", "Tháng 6",
	"Tháng 7", "Tháng 8", "Tháng 9", "Tháng 10", "Tháng 11", "Tháng 12",
}

// Moon phase emojis (based on lunar day)
var moonEmojis = []string{
	"🌑", // New moon (day 1, ~29-30)
	"🌒", // Waxing crescent (day 2-6)
	"🌓", // First quarter (day 7-8)
	"🌔", // Waxing gibbous (day 9-14)
	"🌕", // Full moon (day 15-16)
	"🌖", // Waning gibbous (day 17-21)
	"🌗", // Last quarter (day 22-23)
	"🌘", // Waning crescent (day 24-28)
}

// Options for display formatting
type Options struct {
	ShowEmoji    bool
	LunarOnly    bool
	TerminalWidth int
}

// getMoonEmoji returns moon emoji based on lunar day
func getMoonEmoji(lunarDay int) string {
	switch {
	case lunarDay == 1 || lunarDay >= 29:
		return moonEmojis[0] // New
	case lunarDay <= 6:
		return moonEmojis[1] // Waxing crescent
	case lunarDay <= 8:
		return moonEmojis[2] // First quarter
	case lunarDay <= 14:
		return moonEmojis[3] // Waxing gibbous
	case lunarDay <= 16:
		return moonEmojis[4] // Full
	case lunarDay <= 21:
		return moonEmojis[5] // Waning gibbous
	case lunarDay <= 23:
		return moonEmojis[6] // Last quarter
	default:
		return moonEmojis[7] // Waning crescent
	}
}

// centerText centers text within a given width
func centerText(text string, width int) string {
	textLen := len([]rune(text))
	if textLen >= width {
		return text
	}
	padding := (width - textLen) / 2
	return strings.Repeat(" ", padding) + text
}

// FormatMonth formats a single month grid for terminal output
func FormatMonth(grid calendar.MonthGrid, opts Options) string {
	var sb strings.Builder
	cellWidth := 4 // Width per day cell
	totalWidth := cellWidth * 7

	// Color definitions
	headerColor := color.New(color.FgYellow, color.Bold)
	dayNameColor := color.New(color.FgWhite, color.Bold)
	gregorianColor := color.New(color.FgWhite)
	lunarColor := color.New(color.FgCyan, color.Faint) // Dimmer cyan
	todayGregorian := color.New(color.FgBlack, color.BgWhite, color.Bold)
	todayLunar := color.New(color.FgBlack, color.BgCyan)

	// Header: Month, Year (Năm Can Chi)
	header := fmt.Sprintf("%s, %d (Năm %s)", monthNames[grid.Month], grid.Year, grid.LunarYear.CanChi)
	sb.WriteString(centerText(headerColor.Sprint(header), totalWidth+11) + "\n") // +11 for ANSI codes

	// Day names header
	for i, name := range dayNames {
		if i > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(dayNameColor.Sprintf("%3s", name))
	}
	sb.WriteString("\n")

	// Calendar grid
	for _, week := range grid.Days {
		// Gregorian row (white)
		if !opts.LunarOnly {
			for i, day := range week {
				if i > 0 {
					sb.WriteString(" ")
				}
				if day == nil {
					sb.WriteString("   ")
				} else {
					dayStr := fmt.Sprintf("%3d", day.Gregorian.Day())
					if day.IsToday {
						sb.WriteString(todayGregorian.Sprint(dayStr))
					} else {
						sb.WriteString(gregorianColor.Sprint(dayStr))
					}
				}
			}
			sb.WriteString("\n")
		}

		// Lunar row (cyan)
		for i, day := range week {
			if i > 0 {
				sb.WriteString(" ")
			}
			if day == nil {
				sb.WriteString("   ")
			} else {
				if opts.ShowEmoji {
					// With emoji mode, show emoji instead of lunar day number
					emoji := getMoonEmoji(day.Lunar.Day)
					if day.IsToday {
						sb.WriteString(todayLunar.Sprint(emoji) + " ")
					} else {
						sb.WriteString(emoji + " ")
					}
				} else {
					lunarStr := fmt.Sprintf("%3d", day.Lunar.Day)
					if day.IsToday {
						sb.WriteString(todayLunar.Sprint(lunarStr))
					} else {
						sb.WriteString(lunarColor.Sprint(lunarStr))
					}
				}
			}
		}
		sb.WriteString("\n\n") // Extra line between weeks
	}

	return sb.String()
}

// FormatYear formats all 12 months in 3 columns
func FormatYear(grids []calendar.MonthGrid, opts Options) string {
	var sb strings.Builder

	// Display in 3 columns (4 rows)
	for row := 0; row < 4; row++ {
		// Format 3 months for this row
		months := make([]string, 3)
		for col := 0; col < 3; col++ {
			monthIdx := row*3 + col
			if monthIdx < len(grids) {
				months[col] = FormatMonth(grids[monthIdx], opts)
			}
		}

		// Split each month into lines and print side by side
		lines := make([][]string, 3)
		maxLines := 0
		for i, m := range months {
			lines[i] = strings.Split(strings.TrimRight(m, "\n"), "\n")
			if len(lines[i]) > maxLines {
				maxLines = len(lines[i])
			}
		}

		for lineIdx := 0; lineIdx < maxLines; lineIdx++ {
			for col := 0; col < 3; col++ {
				if col > 0 {
					sb.WriteString("  ")
				}
				if lineIdx < len(lines[col]) {
					sb.WriteString(fmt.Sprintf("%-28s", lines[col][lineIdx]))
				} else {
					sb.WriteString(strings.Repeat(" ", 28))
				}
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// FormatThreeMonths formats 3 months side by side
func FormatThreeMonths(grids []calendar.MonthGrid, opts Options) string {
	var sb strings.Builder

	// Format each month
	months := make([]string, 3)
	for i, grid := range grids {
		months[i] = FormatMonth(grid, opts)
	}

	// Split each month into lines and print side by side
	lines := make([][]string, 3)
	maxLines := 0
	for i, m := range months {
		lines[i] = strings.Split(strings.TrimRight(m, "\n"), "\n")
		if len(lines[i]) > maxLines {
			maxLines = len(lines[i])
		}
	}

	for lineIdx := 0; lineIdx < maxLines; lineIdx++ {
		for col := 0; col < 3; col++ {
			if col > 0 {
				sb.WriteString("  ")
			}
			if lineIdx < len(lines[col]) {
				sb.WriteString(fmt.Sprintf("%-28s", lines[col][lineIdx]))
			} else {
				sb.WriteString(strings.Repeat(" ", 28))
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
