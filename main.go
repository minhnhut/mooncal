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

func main() {
	// Flags
	printMode := flag.Bool("p", false, "Chế độ in (không dùng TUI)")
	showYear := flag.Bool("y", false, "Hiển thị cả năm (chỉ dùng với -p)")
	showThree := flag.Bool("3", false, "Hiển thị 3 tháng (chỉ dùng với -p)")
	showEmoji := flag.Bool("e", false, "Hiển thị emoji pha mặt trăng (chỉ dùng với -p)")
	lunarOnly := flag.Bool("l", false, "Chỉ hiển thị ngày âm lịch (chỉ dùng với -p)")
	showHelp := flag.Bool("h", false, "Hiển thị trợ giúp")
	showVersion := flag.Bool("v", false, "Hiển thị phiên bản")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "mooncal - Lịch Âm Việt Nam\n\n")
		fmt.Fprintf(os.Stderr, "Sử dụng: mooncal [tùy chọn] [[tháng] năm]\n\n")
		fmt.Fprintf(os.Stderr, "Tùy chọn:\n")
		fmt.Fprintf(os.Stderr, "  -p        Chế độ in (không dùng TUI tương tác)\n")
		fmt.Fprintf(os.Stderr, "  -y        Hiển thị cả năm (dùng với -p)\n")
		fmt.Fprintf(os.Stderr, "  -3        Hiển thị 3 tháng (dùng với -p)\n")
		fmt.Fprintf(os.Stderr, "  -e        Hiển thị emoji pha mặt trăng (dùng với -p)\n")
		fmt.Fprintf(os.Stderr, "  -l        Chỉ hiển thị ngày âm lịch (dùng với -p)\n")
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
		fmt.Fprintf(os.Stderr, "  mooncal -p -y 2026   In cả năm 2026\n")
		fmt.Fprintf(os.Stderr, "  mooncal -p -3        In 3 tháng liên tiếp\n")
		fmt.Fprintf(os.Stderr, "  mooncal -p -e        In với emoji mặt trăng\n")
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
