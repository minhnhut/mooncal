package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/minhnhut/mooncal/internal/calendar"
	"github.com/minhnhut/mooncal/internal/display"
	"github.com/minhnhut/mooncal/internal/tui"
)

var (
	version = "0.1.0"
)

// Moon phase emojis
var moonEmojis = []string{"🌑", "🌒", "🌓", "🌔", "🌕", "🌖", "🌗", "🌘"}

var lunarMonthNames = []string{
	"", "Giêng", "Hai", "Ba", "Tư", "Năm", "Sáu",
	"Bảy", "Tám", "Chín", "Mười", "Một", "Chạp",
}

func getMoonPhaseIndex(lunarDay int) int {
	switch {
	case lunarDay == 1 || lunarDay >= 29:
		return 0
	case lunarDay <= 6:
		return 1
	case lunarDay <= 8:
		return 2
	case lunarDay <= 14:
		return 3
	case lunarDay <= 16:
		return 4
	case lunarDay <= 21:
		return 5
	case lunarDay <= 23:
		return 6
	default:
		return 7
	}
}

func main() {
	// Flags
	printMode := flag.Bool("p", false, "Chế độ in lịch tháng")
	showYear := flag.Bool("y", false, "Hiển thị cả năm (dùng với -p)")
	showThree := flag.Bool("3", false, "Hiển thị 3 tháng (dùng với -p)")
	showEmoji := flag.Bool("e", false, "Hiển thị emoji pha mặt trăng (dùng với -p)")
	lunarOnly := flag.Bool("l", false, "Chỉ hiển thị ngày âm lịch (dùng với -p)")
	showHelp := flag.Bool("h", false, "Hiển thị trợ giúp")
	showVersion := flag.Bool("v", false, "Hiển thị phiên bản")

	// Current day mode flags (for tmux/statusline)
	currentDay := flag.Bool("c", false, "Chế độ ngày hiện tại (cho tmux/statusline)")
	showLunarDay := flag.Bool("d", false, "In ngày âm lịch (dùng với -c)")
	showMoon := flag.Bool("m", false, "In emoji pha trăng (dùng với -c)")
	showStatus := flag.Bool("s", false, "In Hoàng Đạo/Hắc Đạo (dùng với -c)")
	showCanChi := flag.Bool("k", false, "In Can Chi ngày (dùng với -c)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "mooncal - Lịch Âm Việt Nam\n\n")
		fmt.Fprintf(os.Stderr, "Sử dụng: mooncal [tùy chọn] [[tháng] năm]\n\n")
		fmt.Fprintf(os.Stderr, "Chế độ lịch tháng:\n")
		fmt.Fprintf(os.Stderr, "  -p        In lịch tháng (không dùng TUI)\n")
		fmt.Fprintf(os.Stderr, "  -y        Hiển thị cả năm (dùng với -p)\n")
		fmt.Fprintf(os.Stderr, "  -3        Hiển thị 3 tháng (dùng với -p)\n")
		fmt.Fprintf(os.Stderr, "  -e        Hiển thị emoji pha trăng (dùng với -p)\n")
		fmt.Fprintf(os.Stderr, "  -l        Chỉ hiển thị ngày âm lịch (dùng với -p)\n\n")
		fmt.Fprintf(os.Stderr, "Chế độ ngày hiện tại (cho tmux/statusline):\n")
		fmt.Fprintf(os.Stderr, "  -c        In thông tin ngày hôm nay\n")
		fmt.Fprintf(os.Stderr, "  -c -d     Chỉ in ngày âm lịch (vd: 17)\n")
		fmt.Fprintf(os.Stderr, "  -c -m     Chỉ in emoji pha trăng (vd: 🌔)\n")
		fmt.Fprintf(os.Stderr, "  -c -s     Chỉ in Hoàng Đạo ✓ / Hắc Đạo ─\n")
		fmt.Fprintf(os.Stderr, "  -c -k     Chỉ in Can Chi ngày (vd: Giáp Tý)\n\n")
		fmt.Fprintf(os.Stderr, "Khác:\n")
		fmt.Fprintf(os.Stderr, "  -h        Hiển thị trợ giúp này\n")
		fmt.Fprintf(os.Stderr, "  -v        Hiển thị phiên bản\n\n")
		fmt.Fprintf(os.Stderr, "Chế độ TUI (mặc định):\n")
		fmt.Fprintf(os.Stderr, "  h/l       Ngày trước/sau\n")
		fmt.Fprintf(os.Stderr, "  j/k       Tuần sau/trước\n")
		fmt.Fprintf(os.Stderr, "  H/L hoặc [/]  Tháng trước/sau\n")
		fmt.Fprintf(os.Stderr, "  g/G       Đầu/cuối tháng\n")
		fmt.Fprintf(os.Stderr, "  t         Về hôm nay\n")
		fmt.Fprintf(os.Stderr, "  v/tab     Đổi chế độ xem\n")
		fmt.Fprintf(os.Stderr, "  Enter     Xem chi tiết ngày\n")
		fmt.Fprintf(os.Stderr, "  ⌫/Esc     Quay lại lịch\n")
		fmt.Fprintf(os.Stderr, "  ?         Hiện/ẩn trợ giúp\n")
		fmt.Fprintf(os.Stderr, "  q         Thoát\n\n")
		fmt.Fprintf(os.Stderr, "Ví dụ:\n")
		fmt.Fprintf(os.Stderr, "  mooncal              TUI tương tác\n")
		fmt.Fprintf(os.Stderr, "  mooncal -p           In tháng hiện tại\n")
		fmt.Fprintf(os.Stderr, "  mooncal -p 1 2026    In tháng 1 năm 2026\n")
		fmt.Fprintf(os.Stderr, "  mooncal -c           In đầy đủ ngày hôm nay\n")
		fmt.Fprintf(os.Stderr, "  mooncal -c -m -d     In emoji và ngày âm\n")
	}

	flag.Parse()

	if *showHelp {
		flag.Usage()
		os.Exit(0)
	}

	if *showVersion {
		fmt.Printf("mooncal version %s\n", version)
		os.Exit(0)
	}

	// Current day mode (for tmux/statusline)
	if *currentDay {
		now := time.Now()
		lunar := calendar.GetLunarDate(now)
		dayCanChi := calendar.GetDayCanChi(now)
		hoangDao := calendar.GetHoangDao(lunar.Month, dayCanChi)
		clashInfo := calendar.GetClashInfo(dayCanChi)
		directionInfo := calendar.GetDirectionInfo(dayCanChi)

		// If no specific flags, print full info
		if !*showLunarDay && !*showMoon && !*showStatus && !*showCanChi {
			// Full format: 🌔 17/Chạp Giáp_Tý ✓ Xung:Ngọ Sát:Nam
			moonEmoji := moonEmojis[getMoonPhaseIndex(lunar.Day)]
			monthName := lunarMonthNames[lunar.Month]
			status := "─"
			if hoangDao.IsHoangDao {
				status = "✓"
			}
			fmt.Printf("%s %d/%s %s %s Xung:%s Sát:%s",
				moonEmoji, lunar.Day, monthName, dayCanChi.CanChi, status,
				clashInfo.ClashAnimal, directionInfo.EvilDir)
			os.Exit(0)
		}

		// Print specific requested values (can combine multiple)
		var parts []string
		if *showMoon {
			parts = append(parts, moonEmojis[getMoonPhaseIndex(lunar.Day)])
		}
		if *showLunarDay {
			parts = append(parts, fmt.Sprintf("%d", lunar.Day))
		}
		if *showCanChi {
			parts = append(parts, dayCanChi.CanChi)
		}
		if *showStatus {
			if hoangDao.IsHoangDao {
				parts = append(parts, "✓")
			} else {
				parts = append(parts, "─")
			}
		}

		for i, part := range parts {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Print(part)
		}

		// If only -c with no other flags and we got here, also show directions
		if len(parts) == 0 {
			fmt.Printf("Hỷ Thần: %s • Tài Thần: %s", directionInfo.GodOfJoy, directionInfo.GodOfWealth)
		}
		os.Exit(0)
	}

	// If not print mode, run TUI
	if !*printMode && !*showYear && !*showThree {
		if err := tui.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Lỗi: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Print mode
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	// Parse positional arguments
	args := flag.Args()
	if len(args) == 1 {
		if y, err := strconv.Atoi(args[0]); err == nil {
			if y > 12 {
				year = y
			} else {
				month = y
			}
		}
	} else if len(args) == 2 {
		if m, err := strconv.Atoi(args[0]); err == nil {
			month = m
		}
		if y, err := strconv.Atoi(args[1]); err == nil {
			year = y
		}
	}

	// Validate
	if month < 1 || month > 12 {
		fmt.Fprintf(os.Stderr, "Lỗi: Tháng phải từ 1 đến 12\n")
		os.Exit(1)
	}
	if year < 1900 || year > 2100 {
		fmt.Fprintf(os.Stderr, "Lỗi: Năm phải từ 1900 đến 2100\n")
		os.Exit(1)
	}

	// Display options
	opts := display.Options{
		ShowEmoji: *showEmoji,
		LunarOnly: *lunarOnly,
	}

	// Generate and display
	if *showYear {
		grids := calendar.GenerateYearGrids(year)
		fmt.Print(display.FormatYear(grids, opts))
	} else if *showThree {
		grids := calendar.GenerateThreeMonths(year, month)
		fmt.Print(display.FormatThreeMonths(grids, opts))
	} else {
		grid := calendar.GenerateMonthGrid(year, month)
		fmt.Print(display.FormatMonth(grid, opts))
	}
}
