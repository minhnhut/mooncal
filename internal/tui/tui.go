package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/minhnhut/mooncal/internal/calendar"
)

// Vietnamese day names
var dayNamesShort = []string{"T2", "T3", "T4", "T5", "T6", "T7", "CN"}
var dayNamesFull = []string{"Thứ Hai", "Thứ Ba", "Thứ Tư", "Thứ Năm", "Thứ Sáu", "Thứ Bảy", "Chủ Nhật"}

// Vietnamese month names
var monthNames = []string{
	"", "Tháng 1", "Tháng 2", "Tháng 3", "Tháng 4", "Tháng 5", "Tháng 6",
	"Tháng 7", "Tháng 8", "Tháng 9", "Tháng 10", "Tháng 11", "Tháng 12",
}

var lunarMonthNames = []string{
	"", "Giêng", "Hai", "Ba", "Tư", "Năm", "Sáu",
	"Bảy", "Tám", "Chín", "Mười", "Một", "Chạp",
}

// Moon phase emojis
var moonEmojis = []string{"🌑", "🌒", "🌓", "🌔", "🌕", "🌖", "🌗", "🌘"}
var moonPhaseNames = []string{
	"Trăng non", "Trăng lưỡi liềm đầu tháng", "Bán nguyệt đầu tháng", "Trăng khuyết đầu tháng",
	"Trăng tròn", "Trăng khuyết cuối tháng", "Bán nguyệt cuối tháng", "Trăng lưỡi liềm cuối tháng",
}

// Five elements symbols and colors
var elementEmojis = []string{"🌳", "🔥", "🪨", "💰", "💧"}
var elementShort = []string{"Mộc", "Hỏa", "Thổ", "Kim", "Thủy"}

// ViewMode represents different calendar display modes
type ViewMode int

const (
	ViewLunarDay   ViewMode = iota // Show lunar day numbers
	ViewMoonPhase                  // Show moon phase emoji
	ViewNguHanh                    // Show Five Elements
	ViewHoangDao                   // Show Hoàng Đạo / Hắc Đạo
	ViewModeCount                  // Total number of modes (for cycling)
)

var viewModeNames = []string{"Ngày Âm", "Trăng", "Ngũ Hành", "Hoàng Đạo"}

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("220"))

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("255"))

	normalDayStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255"))

	lunarDayStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("37")).
			Faint(true)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("220"))

	todayStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("39"))

	detailBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1)

	calendarBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("62")).
				Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)

// Key bindings
type keyMap struct {
	Left      key.Binding
	Right     key.Binding
	Up        key.Binding
	Down      key.Binding
	PrevMonth key.Binding
	NextMonth key.Binding
	Today     key.Binding
	ViewMode  key.Binding
	FirstDay  key.Binding
	LastDay   key.Binding
	Quit      key.Binding
	Help      key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Left, k.Right, k.Up, k.Down, k.PrevMonth, k.NextMonth, k.Today, k.ViewMode, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Left, k.Right, k.Up, k.Down},
		{k.PrevMonth, k.NextMonth, k.Today, k.FirstDay, k.LastDay},
		{k.ViewMode, k.Quit, k.Help},
	}
}

var keys = keyMap{
	Left: key.NewBinding(
		key.WithKeys("h", "left"),
		key.WithHelp("h/←", "ngày trước"),
	),
	Right: key.NewBinding(
		key.WithKeys("l", "right"),
		key.WithHelp("l/→", "ngày sau"),
	),
	Up: key.NewBinding(
		key.WithKeys("k", "up"),
		key.WithHelp("k/↑", "tuần trước"),
	),
	Down: key.NewBinding(
		key.WithKeys("j", "down"),
		key.WithHelp("j/↓", "tuần sau"),
	),
	PrevMonth: key.NewBinding(
		key.WithKeys("H", "["),
		key.WithHelp("H/[", "tháng trước"),
	),
	NextMonth: key.NewBinding(
		key.WithKeys("L", "]"),
		key.WithHelp("L/]", "tháng sau"),
	),
	Today: key.NewBinding(
		key.WithKeys("t"),
		key.WithHelp("t", "hôm nay"),
	),
	ViewMode: key.NewBinding(
		key.WithKeys("v", "tab"),
		key.WithHelp("v/tab", "đổi view"),
	),
	FirstDay: key.NewBinding(
		key.WithKeys("g"),
		key.WithHelp("g", "đầu tháng"),
	),
	LastDay: key.NewBinding(
		key.WithKeys("G"),
		key.WithHelp("G", "cuối tháng"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "thoát"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "trợ giúp"),
	),
}

// Layout mode based on screen size
type LayoutMode int

const (
	LayoutFull      LayoutMode = iota // Calendar + Detail side by side
	LayoutCompact                     // Calendar only
	LayoutSingleDay                   // Detail only (for very small screens)
)

// Width thresholds for responsive layout
const (
	minWidthFull    = 65 // Calendar (~32) + Detail (~30) + borders
	minWidthCompact = 35 // Calendar only
)

// Height thresholds for responsive layout
const (
	minHeightExtra  = 32 // Extra space for "Không nên" section
	minHeightFull   = 27 // Full layout with all details including Nên làm
	minHeightHigh   = 23 // Hướng xuất hành + Giờ Hoàng Đạo, hide Nên làm
	minHeightMedium = 19 // Hide Hướng xuất hành, compact Giờ tốt, Nên làm count
	minHeightSmall  = 15 // Minimal
	minHeightNapAm  = 37 // Side panel has room for the nạp âm line
)

// HeightMode for vertical responsiveness
type HeightMode int

const (
	HeightFull   HeightMode = iota // All details shown including Nên làm
	HeightHigh                     // Hướng xuất hành + Giờ Hoàng Đạo, no Nên làm
	HeightMedium                   // Compact Giờ tốt, Nên làm count only
	HeightSmall                    // Minimal info only
)

// Model is the Bubbletea model
type Model struct {
	selectedDate      time.Time
	today             time.Time
	viewMode          ViewMode
	keys              keyMap
	width             int
	height            int
	showHelp          bool       // Toggle full help display
	singleDayView     bool       // Force single day view (user toggled)
	layoutMode        LayoutMode // Current layout based on width
	heightMode        HeightMode // Current height mode for vertical space
	viewport          viewport.Model // Scrollable viewport for detail view
	viewportReady     bool           // Viewport initialized
	lastViewportDate  time.Time      // Track when content was last set
}

// NewModel creates a new TUI model
func NewModel() Model {
	now := time.Now()
	return Model{
		selectedDate:  now,
		today:         time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local),
		viewMode:      ViewLunarDay,
		keys:          keys,
		showHelp:      false,
		singleDayView: false,
		layoutMode:    LayoutFull,
		heightMode:    HeightFull,
	}
}

// Init implements tea.Model
func (m Model) Init() tea.Cmd {
	return nil
}

// updateViewportContent sets the viewport content for the current date
func (m *Model) updateViewportContent() {
	if m.viewportReady {
		fullDetail := (*m).renderFullDetail()
		m.viewport.SetContent(fullDetail)
	}
}

// updateLayoutMode determines the layout based on width and height
func (m *Model) updateLayoutMode() {
	// Width-based layout
	if m.singleDayView {
		m.layoutMode = LayoutSingleDay
	} else if m.width >= minWidthFull {
		m.layoutMode = LayoutFull
	} else if m.width >= minWidthCompact {
		m.layoutMode = LayoutCompact
	} else {
		m.layoutMode = LayoutSingleDay
	}

	// Height-based mode
	if m.height >= minHeightFull {
		m.heightMode = HeightFull
	} else if m.height >= minHeightHigh {
		m.heightMode = HeightHigh
	} else if m.height >= minHeightMedium {
		m.heightMode = HeightMedium
	} else {
		m.heightMode = HeightSmall
	}
}

// Update implements tea.Model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateLayoutMode()

		// Initialize or resize viewport for single day view
		// Account for: box border (2) + box padding (0) + header (1) + help (1) = 4
		viewportHeight := m.height - 4
		if viewportHeight < 5 {
			viewportHeight = 5
		}
		viewportWidth := m.width - 8
		if viewportWidth < 20 {
			viewportWidth = 20
		}

		if !m.viewportReady {
			m.viewport = viewport.New(viewportWidth, viewportHeight)
			m.viewport.YPosition = 0
			m.viewportReady = true
		} else {
			m.viewport.Width = viewportWidth
			m.viewport.Height = viewportHeight
		}

	case tea.KeyMsg:
		// In singleDayView, j/k scroll the viewport, Ctrl+D/U for page scroll
		if m.singleDayView && m.viewportReady {
			switch msg.String() {
			case "j", "down":
				m.viewport.LineDown(1)
				return m, nil
			case "k", "up":
				m.viewport.LineUp(1)
				return m, nil
			case "ctrl+d":
				m.viewport.HalfViewDown()
				return m, nil
			case "ctrl+u":
				m.viewport.HalfViewUp()
				return m, nil
			}
		}

		switch {
		case key.Matches(msg, m.keys.Quit):
			// In single day view, q goes back to calendar; otherwise quit
			if m.singleDayView {
				m.singleDayView = false
				m.viewport.GotoTop()
				m.updateLayoutMode()
			} else {
				return m, tea.Quit
			}

		case key.Matches(msg, m.keys.Help):
			m.showHelp = !m.showHelp

		case msg.String() == "enter":
			// Enter single day view (if not already in it due to small width)
			if m.layoutMode != LayoutSingleDay {
				m.singleDayView = true
				m.viewport.GotoTop()
				m.updateViewportContent()
				m.updateLayoutMode()
			}

		case msg.String() == "backspace" || msg.String() == "delete":
			// Exit single day view
			if m.singleDayView {
				m.singleDayView = false
				m.viewport.GotoTop()
				m.updateLayoutMode()
			}

		case msg.String() == "esc":
			// Escape closes help or exits single day view
			if m.showHelp {
				m.showHelp = false
			} else if m.singleDayView {
				m.singleDayView = false
				m.viewport.GotoTop()
				m.updateLayoutMode()
			}

		case key.Matches(msg, m.keys.Left):
			m.selectedDate = m.selectedDate.AddDate(0, 0, -1)
			if m.singleDayView {
				m.viewport.GotoTop()
				m.updateViewportContent()
			}

		case key.Matches(msg, m.keys.Right):
			m.selectedDate = m.selectedDate.AddDate(0, 0, 1)
			if m.singleDayView {
				m.viewport.GotoTop()
				m.updateViewportContent()
			}

		case key.Matches(msg, m.keys.Up):
			// In calendar view, go up a week
			if !m.singleDayView {
				m.selectedDate = m.selectedDate.AddDate(0, 0, -7)
			}

		case key.Matches(msg, m.keys.Down):
			// In calendar view, go down a week
			if !m.singleDayView {
				m.selectedDate = m.selectedDate.AddDate(0, 0, 7)
			}

		case key.Matches(msg, m.keys.PrevMonth):
			m.selectedDate = m.selectedDate.AddDate(0, -1, 0)
			if m.singleDayView {
				m.viewport.GotoTop()
			}

		case key.Matches(msg, m.keys.NextMonth):
			m.selectedDate = m.selectedDate.AddDate(0, 1, 0)
			if m.singleDayView {
				m.viewport.GotoTop()
			}

		case key.Matches(msg, m.keys.Today):
			m.selectedDate = m.today
			if m.singleDayView {
				m.viewport.GotoTop()
			}

		case key.Matches(msg, m.keys.ViewMode):
			m.viewMode = (m.viewMode + 1) % ViewModeCount

		case key.Matches(msg, m.keys.FirstDay):
			m.selectedDate = time.Date(m.selectedDate.Year(), m.selectedDate.Month(), 1, 0, 0, 0, 0, time.Local)
			if m.singleDayView {
				m.viewport.GotoTop()
			}

		case key.Matches(msg, m.keys.LastDay):
			// Go to first day of next month, then back one day
			nextMonth := m.selectedDate.AddDate(0, 1, 0)
			m.selectedDate = time.Date(nextMonth.Year(), nextMonth.Month(), 1, 0, 0, 0, 0, time.Local).AddDate(0, 0, -1)
			if m.singleDayView {
				m.viewport.GotoTop()
			}
		}
	}

	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

// View implements tea.Model
func (m Model) View() string {
	var content string

	switch m.layoutMode {
	case LayoutFull:
		// Calendar + Detail side by side
		calendarView := m.renderCalendar()
		detailView := m.renderDetail()
		content = lipgloss.JoinHorizontal(
			lipgloss.Top,
			calendarBoxStyle.Render(calendarView),
			"  ",
			detailBoxStyle.Render(detailView),
		)
	case LayoutCompact:
		// Calendar only
		calendarView := m.renderCalendar()
		content = calendarBoxStyle.Render(calendarView)
	case LayoutSingleDay:
		// Detail only (single day view) - use viewport for scrolling
		if m.singleDayView && m.viewportReady {
			// Show scroll position
			scrollPct := int(m.viewport.ScrollPercent() * 100)
			scrollInfo := fmt.Sprintf(" %d%%", scrollPct)

			header := titleStyle.Render("Chi tiết ngày") + helpStyle.Render(scrollInfo) + "\n"
			viewportContent := header + m.viewport.View()
			content = detailBoxStyle.Render(viewportContent)
		} else {
			detailView := m.renderDetail()
			content = detailBoxStyle.Render(detailView)
		}
	}

	// Help section - adjust based on height and mode
	var helpView string
	if m.showHelp && m.heightMode != HeightSmall {
		// Full help overlay - different for singleDayView
		var helpLines []string
		if m.singleDayView {
			helpLines = []string{
				"╭─────────────────────────────────────╮",
				"│     Chi tiết ngày - Phím tắt        │",
				"├─────────────────────────────────────┤",
				"│  j/↓      Cuộn xuống                │",
				"│  k/↑      Cuộn lên                  │",
				"│  Ctrl+D   Cuộn nửa trang xuống      │",
				"│  Ctrl+U   Cuộn nửa trang lên        │",
				"│  h/←      Ngày trước                │",
				"│  l/→      Ngày sau                  │",
				"│  H/[      Tháng trước               │",
				"│  L/]      Tháng sau                 │",
				"│  t        Về hôm nay                │",
				"│  ⌫/Esc    Quay lại lịch             │",
				"│  q        Quay lại lịch             │",
				"╰─────────────────────────────────────╯",
			}
		} else {
			helpLines = []string{
				"╭─────────────────────────────────────╮",
				"│           Phím tắt                  │",
				"├─────────────────────────────────────┤",
				"│  h/←      Ngày trước                │",
				"│  l/→      Ngày sau                  │",
				"│  k/↑      Tuần trước                │",
				"│  j/↓      Tuần sau                  │",
				"│  H/[      Tháng trước               │",
				"│  L/]      Tháng sau                 │",
				"│  g        Đầu tháng                 │",
				"│  G        Cuối tháng                │",
				"│  t        Về hôm nay                │",
				"│  v/Tab    Đổi chế độ xem            │",
				"│  Enter    Xem chi tiết ngày         │",
				"│  q        Thoát                     │",
				"├─────────────────────────────────────┤",
				fmt.Sprintf("│  View: %-28s │", viewModeNames[m.viewMode]),
				"╰─────────────────────────────────────╯",
			}
		}
		helpView = helpStyle.Render(strings.Join(helpLines, "\n"))
	} else if m.heightMode == HeightSmall {
		// Ultra-minimal: just essential keys
		if m.singleDayView {
			helpView = helpStyle.Render("jk cuộn  ^D/^U trang  q quay lại")
		} else {
			helpView = helpStyle.Render("hjkl nav  ? help  q quit")
		}
	} else {
		// Single line help - keep it short
		if m.singleDayView {
			helpView = helpStyle.Render("jk cuộn  ^D/^U trang  hl ngày  q quay lại")
		} else {
			helpView = helpStyle.Render("hjkl nav  ↵ chi tiết  ? help  q quit")
		}
	}

	// Always join content and help directly (no extra spacing)
	return lipgloss.JoinVertical(lipgloss.Left, content, helpView)
}

// renderCalendar renders the calendar grid
func (m Model) renderCalendar() string {
	var sb strings.Builder
	year := m.selectedDate.Year()
	month := int(m.selectedDate.Month())

	// Calendar width: 7 days × 4 chars = 28 chars
	calWidth := 27

	// Get lunar year info
	midMonth := time.Date(year, time.Month(month), 15, 0, 0, 0, 0, time.Local)
	lunarYear := calendar.GetLunarDate(midMonth)

	// Header (centered) - compact in small height
	var header string
	if m.heightMode == HeightSmall {
		header = fmt.Sprintf("%d/%d %s", month, year, lunarYear.CanChi)
	} else {
		header = fmt.Sprintf("%s, %d (Năm %s)", monthNames[month], year, lunarYear.CanChi)
	}
	centeredHeader := lipgloss.NewStyle().Width(calWidth).Align(lipgloss.Center).Render(titleStyle.Render(header))

	if m.heightMode == HeightSmall {
		sb.WriteString(centeredHeader + "\n")
	} else {
		sb.WriteString(centeredHeader + "\n\n")
	}

	// Day names
	for i, name := range dayNamesShort {
		if i > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(headerStyle.Render(fmt.Sprintf("%3s", name)))
	}
	sb.WriteString("\n")

	// Generate month grid
	grid := calendar.GenerateMonthGrid(year, month)

	// Render weeks
	for _, week := range grid.Days {
		// Gregorian row
		for i, day := range week {
			if i > 0 {
				sb.WriteString(" ")
			}
			if day == nil {
				sb.WriteString("   ")
			} else {
				dayStr := fmt.Sprintf("%3d", day.Gregorian.Day())
				isSelected := day.Gregorian.Year() == m.selectedDate.Year() &&
					day.Gregorian.Month() == m.selectedDate.Month() &&
					day.Gregorian.Day() == m.selectedDate.Day()
				isToday := day.IsToday

				if isSelected {
					sb.WriteString(selectedStyle.Render(dayStr))
				} else if isToday {
					sb.WriteString(todayStyle.Render(dayStr))
				} else {
					sb.WriteString(normalDayStyle.Render(dayStr))
				}
			}
		}
		sb.WriteString("\n")

		// Second row (based on view mode) - skip in HeightSmall
		if m.heightMode != HeightSmall {
			for i, day := range week {
				if i > 0 {
					sb.WriteString(" ")
				}
				if day == nil {
					sb.WriteString("   ")
				} else {
					sb.WriteString(m.renderDayCell(day))
				}
			}
			// Spacing between weeks - reduced in HeightMedium
			if m.heightMode == HeightMedium {
				sb.WriteString("\n")
			} else {
				sb.WriteString("\n\n")
			}
		}
	}

	return sb.String()
}

// renderDayCell renders a single day cell based on view mode
func (m Model) renderDayCell(day *calendar.DayInfo) string {
	switch m.viewMode {
	case ViewMoonPhase:
		emoji := getMoonEmoji(day.Lunar.Day)
		return " " + emoji // Right-aligned

	case ViewNguHanh:
		dayCanChi := calendar.GetDayCanChi(day.Gregorian)
		nguHanh := calendar.GetNguHanh(dayCanChi)
		return " " + nguHanh.Symbol // Right-aligned

	case ViewHoangDao:
		dayCanChi := calendar.GetDayCanChi(day.Gregorian)
		hoangDao := calendar.GetHoangDao(day.Lunar.Month, dayCanChi)
		if hoangDao.IsHoangDao {
			return lipgloss.NewStyle().Foreground(lipgloss.Color("82")).Render("  ━") // Right-aligned, green
		}
		return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("  ─") // Right-aligned, gray

	default: // ViewLunarDay
		lunarStr := fmt.Sprintf("%3d", day.Lunar.Day)
		return lunarDayStyle.Render(lunarStr)
	}
}

// renderDetail renders the detail panel (stacked layout)
func (m Model) renderDetail() string {
	lunar := calendar.GetLunarDate(m.selectedDate)
	dayCanChi := calendar.GetDayCanChi(m.selectedDate)
	nguHanh := calendar.GetNguHanh(dayCanChi)
	hoangDao := calendar.GetHoangDao(lunar.Month, dayCanChi)
	gioHoangDao := calendar.GetGioHoangDao(dayCanChi)
	clashInfo := calendar.GetClashInfo(dayCanChi)
	directionInfo := calendar.GetDirectionInfo(dayCanChi)
	lunarInfo := calendar.GetLunarInfo(m.selectedDate) // For Yi/Ji activities

	// Styles
	bigNumStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	subtleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	goodStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	badStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208")) // Orange for clash/evil

	// Weekday
	weekday := int(m.selectedDate.Weekday())
	if weekday == 0 {
		weekday = 6
	} else {
		weekday--
	}

	// Get month Can Chi from lunarInfo
	monthCanChi := lunarInfo.MonthGanZhi
	if lunar.IsLeapMonth {
		monthCanChi += " Nhuận"
	}

	// Single day view with wider layout - use two columns
	if m.singleDayView && m.width >= 50 {
		return m.renderDetailWide(lunar, dayCanChi, nguHanh, hoangDao, gioHoangDao, weekday, monthCanChi)
	}

	var sb strings.Builder

	// HeightSmall and NOT in singleDayView: Ultra-compact
	if m.heightMode == HeightSmall && !m.singleDayView {
		// Line 1: Date info
		sb.WriteString(normalStyle.Render(dayNamesFull[weekday]) + " ")
		sb.WriteString(bigNumStyle.Render(fmt.Sprintf("%d/%d/%d", m.selectedDate.Day(), m.selectedDate.Month(), m.selectedDate.Year())))
		sb.WriteString("\n")

		// Line 2: Lunar info
		sb.WriteString(subtleStyle.Render(fmt.Sprintf("Âm: %d %s (%s)", lunar.Day, monthCanChi, lunar.CanChi)))
		sb.WriteString("\n")

		// Line 3: Can Chi + Hoàng Đạo
		hoangDaoStr := "Hắc Đạo"
		if hoangDao.IsHoangDao {
			hoangDaoStr = "Hoàng Đạo"
		}
		sb.WriteString(normalStyle.Render(fmt.Sprintf("%s %s • %s", dayCanChi.CanChi, nguHanh.Symbol, hoangDaoStr)))
		sb.WriteString("\n")

		return sb.String()
	}

	// Responsive height levels (singleDayView always shows full)
	showFull := m.heightMode == HeightFull || m.singleDayView                        // All sections including Nên làm
	showHigh := m.heightMode == HeightHigh && !m.singleDayView                       // Hướng + Giờ Hoàng Đạo, no Nên làm
	showMedium := m.heightMode == HeightMedium && !m.singleDayView                   // Compact Giờ tốt, Nên làm count
	showDirections := showFull || showHigh                                           // Show Hướng xuất hành
	showGioFull := showFull || showHigh                                              // Show full Giờ Hoàng Đạo

	// === Dương lịch ===
	sb.WriteString(titleStyle.Render("Dương lịch") + "\n")
	sb.WriteString(normalStyle.Render(dayNamesFull[weekday]) + "\n")
	sb.WriteString(bigNumStyle.Render(fmt.Sprintf("%d", m.selectedDate.Day())) + " ")
	sb.WriteString(subtleStyle.Render(fmt.Sprintf("Th.%d/%d", m.selectedDate.Month(), m.selectedDate.Year())))
	if showMedium {
		sb.WriteString("\n")
	} else {
		sb.WriteString("\n\n")
	}

	// === Âm lịch + Ngày Can Chi (compact) ===
	phaseIdx := getMoonPhaseIndex(lunar.Day)
	yinYangSymbol := "+"
	if nguHanh.YinYang == "Âm" {
		yinYangSymbol = "-"
	}
	sb.WriteString(titleStyle.Render("Âm lịch") + " " + moonEmojis[phaseIdx] + "\n")
	sb.WriteString(normalStyle.Render(dayCanChi.CanChi) + " ")
	sb.WriteString(subtleStyle.Render(nguHanh.Symbol + yinYangSymbol) + "\n")
	if showFull && m.height >= minHeightNapAm {
		sb.WriteString(subtleStyle.Render(nguHanh.Element+" · "+calendar.GetNapAm(dayCanChi)) + "\n")
	}
	sb.WriteString(bigNumStyle.Render(fmt.Sprintf("%d", lunar.Day)) + " ")
	sb.WriteString(subtleStyle.Render(monthCanChi+" ("+lunar.CanChi+")") + "\n")

	// === Hoàng Đạo ===
	if hoangDao.IsHoangDao {
		sb.WriteString(goodStyle.Render("Hoàng Đạo ✓ "+hoangDao.Name) + "\n")
	} else {
		sb.WriteString(badStyle.Render("Hắc Đạo ─ "+hoangDao.Name) + "\n")
	}

	// === Xung (Clash animal) ===
	sb.WriteString(warnStyle.Render(fmt.Sprintf("Xung: %s", clashInfo.ClashAnimal)) + "\n")

	// Special days
	if lunar.Day == 1 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Mùng Một") + "\n")
	} else if lunar.Day == 15 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Rằm") + "\n")
	} else if lunar.Day == 30 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Ba mươi") + "\n")
	}

	// === Hướng xuất hành (Travel Directions) ===
	if showDirections {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Hướng xuất hành") + "\n")
		sb.WriteString(subtleStyle.Render(fmt.Sprintf("Hỷ Thần: %s", directionInfo.GodOfJoy)) + "\n")
		sb.WriteString(subtleStyle.Render(fmt.Sprintf("Phúc Thần: %s", directionInfo.GodOfHappiness)) + "\n")
		sb.WriteString(subtleStyle.Render(fmt.Sprintf("Tài Thần: %s", directionInfo.GodOfWealth)) + "\n")
		sb.WriteString(warnStyle.Render(fmt.Sprintf("Sát: %s (tránh)", directionInfo.EvilDir)) + "\n")
	}

	// === Giờ Hoàng Đạo ===
	if showGioFull {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Giờ Hoàng Đạo") + "\n")
		for i := 0; i < 6; i += 2 {
			line := fmt.Sprintf("%s %s • %s %s",
				gioHoangDao[i].Branch, gioHoangDao[i].TimeRange,
				gioHoangDao[i+1].Branch, gioHoangDao[i+1].TimeRange)
			sb.WriteString(goodStyle.Render(line) + "\n")
		}
	} else if showMedium && len(gioHoangDao) > 0 {
		// Compact: show first 2 hours only
		sb.WriteString(titleStyle.Render("Giờ tốt") + " ")
		sb.WriteString(goodStyle.Render(fmt.Sprintf("%s %s, %s %s",
			gioHoangDao[0].Branch, gioHoangDao[0].TimeRange,
			gioHoangDao[1].Branch, gioHoangDao[1].TimeRange)) + "\n")
	}

	// === Nên làm (宜) ===
	if showFull && len(lunarInfo.Yi) > 0 {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Nên làm") + "\n")
		// Show up to 6 activities
		maxYi := 6
		if len(lunarInfo.Yi) < maxYi {
			maxYi = len(lunarInfo.Yi)
		}
		for i := 0; i < maxYi; i += 2 {
			if i+1 < maxYi {
				sb.WriteString(goodStyle.Render(fmt.Sprintf("• %s • %s", lunarInfo.Yi[i], lunarInfo.Yi[i+1])) + "\n")
			} else {
				sb.WriteString(goodStyle.Render(fmt.Sprintf("• %s", lunarInfo.Yi[i])) + "\n")
			}
		}
		if len(lunarInfo.Yi) > maxYi {
			sb.WriteString(subtleStyle.Render(fmt.Sprintf("  ...và %d việc khác", len(lunarInfo.Yi)-maxYi)) + "\n")
		}
	} else if showMedium && len(lunarInfo.Yi) > 0 {
		// Compact: show count only
		sb.WriteString(titleStyle.Render("Nên làm") + " ")
		sb.WriteString(goodStyle.Render(fmt.Sprintf("%d việc", len(lunarInfo.Yi))) + "\n")
	}

	// === Không nên (忌) === Only show when we have extra height
	showKhongNen := (m.height >= minHeightExtra || m.singleDayView) && len(lunarInfo.Ji) > 0
	if showKhongNen {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Không nên") + "\n")
		// Show up to 4 activities
		maxJi := 4
		if len(lunarInfo.Ji) < maxJi {
			maxJi = len(lunarInfo.Ji)
		}
		for i := 0; i < maxJi; i += 2 {
			if i+1 < maxJi {
				sb.WriteString(badStyle.Render(fmt.Sprintf("• %s • %s", lunarInfo.Ji[i], lunarInfo.Ji[i+1])) + "\n")
			} else {
				sb.WriteString(badStyle.Render(fmt.Sprintf("• %s", lunarInfo.Ji[i])) + "\n")
			}
		}
		if len(lunarInfo.Ji) > maxJi {
			sb.WriteString(subtleStyle.Render(fmt.Sprintf("  ...và %d việc khác", len(lunarInfo.Ji)-maxJi)) + "\n")
		}
	}

	return sb.String()
}

// renderDetailWide renders detail in a two-column layout for single day view
func (m Model) renderDetailWide(lunar calendar.LunarDate, dayCanChi calendar.DayCanChi, nguHanh calendar.NguHanh, hoangDao calendar.HoangDao, gioHoangDao []calendar.GioHoangDao, weekday int, monthCanChi string) string {
	// Get additional info
	clashInfo := calendar.GetClashInfo(dayCanChi)
	directionInfo := calendar.GetDirectionInfo(dayCanChi)
	lunarInfo := calendar.GetLunarInfo(m.selectedDate) // For Yi/Ji activities

	// Styles
	bigNumStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	subtleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	goodStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	badStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208"))

	// Calculate column width based on available space (subtract borders, padding, gap)
	availableWidth := m.width - 10 // borders + padding + gap
	colWidth := availableWidth / 2
	if colWidth < 20 {
		colWidth = 20
	}
	if colWidth > 30 {
		colWidth = 30
	}

	// Compact mode for small height
	compact := m.height < 20

	// Build left column (Dương lịch + Can Chi + Hoàng Đạo)
	var leftCol strings.Builder
	leftCol.WriteString(titleStyle.Render("Dương lịch") + " ")
	leftCol.WriteString(normalStyle.Render(dayNamesFull[weekday]) + "\n")
	leftCol.WriteString(bigNumStyle.Render(fmt.Sprintf("%d", m.selectedDate.Day())) + " ")
	leftCol.WriteString(subtleStyle.Render(fmt.Sprintf("Th.%d/%d", m.selectedDate.Month(), m.selectedDate.Year())))
	if compact {
		leftCol.WriteString("\n")
	} else {
		leftCol.WriteString("\n\n")
	}

	leftCol.WriteString(titleStyle.Render("Ngày "+dayCanChi.CanChi) + "\n")
	leftCol.WriteString(normalStyle.Render(fmt.Sprintf("%s %s (%s)", nguHanh.Symbol, nguHanh.Element, nguHanh.YinYang)))
	if compact {
		leftCol.WriteString("\n")
	} else {
		leftCol.WriteString("\n" + subtleStyle.Render("Nạp âm: "+calendar.GetNapAm(dayCanChi)) + "\n\n")
	}

	if hoangDao.IsHoangDao {
		leftCol.WriteString(goodStyle.Render("Hoàng Đạo ✓ "+hoangDao.Name) + "\n")
	} else {
		leftCol.WriteString(badStyle.Render("Hắc Đạo ─ "+hoangDao.Name) + "\n")
	}

	// Clash animal
	leftCol.WriteString(warnStyle.Render(fmt.Sprintf("Xung: %s", clashInfo.ClashAnimal)) + "\n")

	// Hướng xuất hành (Travel directions)
	if !compact {
		leftCol.WriteString("\n")
		leftCol.WriteString(titleStyle.Render("Hướng xuất hành") + "\n")
		leftCol.WriteString(subtleStyle.Render(fmt.Sprintf("Hỷ Thần: %s", directionInfo.GodOfJoy)) + "\n")
		leftCol.WriteString(subtleStyle.Render(fmt.Sprintf("Phúc Thần: %s", directionInfo.GodOfHappiness)) + "\n")
		leftCol.WriteString(subtleStyle.Render(fmt.Sprintf("Tài Thần: %s", directionInfo.GodOfWealth)) + "\n")
		leftCol.WriteString(warnStyle.Render(fmt.Sprintf("Sát: %s (tránh)", directionInfo.EvilDir)) + "\n")
	}

	// Build right column (Âm lịch + Giờ Hoàng Đạo)
	var rightCol strings.Builder
	phaseIdx := getMoonPhaseIndex(lunar.Day)
	rightCol.WriteString(titleStyle.Render("Âm lịch") + " " + moonEmojis[phaseIdx] + "\n")
	rightCol.WriteString(bigNumStyle.Render(fmt.Sprintf("%d", lunar.Day)) + " ")
	rightCol.WriteString(subtleStyle.Render(monthCanChi) + " ")
	rightCol.WriteString(subtleStyle.Render("("+lunar.CanChi+")"))
	if compact {
		rightCol.WriteString("\n")
	} else {
		rightCol.WriteString("\n\n")
	}

	// Special days
	if lunar.Day == 1 {
		rightCol.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Mùng Một") + "\n")
	} else if lunar.Day == 15 {
		rightCol.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Rằm") + "\n")
	} else if lunar.Day == 30 {
		rightCol.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Ba mươi") + "\n")
	}

	if !compact {
		rightCol.WriteString("\n")
	}
	rightCol.WriteString(titleStyle.Render("Giờ Hoàng Đạo") + "\n")
	for i := 0; i < 6; i += 2 {
		line := fmt.Sprintf("%s %s • %s %s",
			gioHoangDao[i].Branch, gioHoangDao[i].TimeRange,
			gioHoangDao[i+1].Branch, gioHoangDao[i+1].TimeRange)
		rightCol.WriteString(subtleStyle.Render(line) + "\n")
	}

	// Yi/Ji activities - add to left column if not compact
	if !compact && len(lunarInfo.Yi) > 0 {
		leftCol.WriteString("\n")
		leftCol.WriteString(titleStyle.Render("Nên làm") + "\n")
		maxYi := 4
		if len(lunarInfo.Yi) < maxYi {
			maxYi = len(lunarInfo.Yi)
		}
		for i := 0; i < maxYi; i++ {
			leftCol.WriteString(goodStyle.Render(fmt.Sprintf("• %s", lunarInfo.Yi[i])) + "\n")
		}
		if len(lunarInfo.Yi) > maxYi {
			leftCol.WriteString(subtleStyle.Render(fmt.Sprintf("  +%d", len(lunarInfo.Yi)-maxYi)) + "\n")
		}
	}

	if !compact && len(lunarInfo.Ji) > 0 {
		rightCol.WriteString("\n")
		rightCol.WriteString(titleStyle.Render("Không nên") + "\n")
		maxJi := 4
		if len(lunarInfo.Ji) < maxJi {
			maxJi = len(lunarInfo.Ji)
		}
		for i := 0; i < maxJi; i++ {
			rightCol.WriteString(badStyle.Render(fmt.Sprintf("• %s", lunarInfo.Ji[i])) + "\n")
		}
		if len(lunarInfo.Ji) > maxJi {
			rightCol.WriteString(subtleStyle.Render(fmt.Sprintf("  +%d", len(lunarInfo.Ji)-maxJi)) + "\n")
		}
	}

	// Style columns with fixed width
	leftStyled := lipgloss.NewStyle().Width(colWidth).Render(leftCol.String())
	rightStyled := lipgloss.NewStyle().Width(colWidth).Render(rightCol.String())

	return lipgloss.JoinHorizontal(lipgloss.Top, leftStyled, " │ ", rightStyled)
}

// getMoonEmoji returns moon emoji based on lunar day
func getMoonEmoji(lunarDay int) string {
	return moonEmojis[getMoonPhaseIndex(lunarDay)]
}

// getMoonPhaseIndex returns moon phase index (0-7) based on lunar day
func getMoonPhaseIndex(lunarDay int) int {
	switch {
	case lunarDay == 1 || lunarDay >= 29:
		return 0 // New
	case lunarDay <= 6:
		return 1 // Waxing crescent
	case lunarDay <= 8:
		return 2 // First quarter
	case lunarDay <= 14:
		return 3 // Waxing gibbous
	case lunarDay <= 16:
		return 4 // Full
	case lunarDay <= 21:
		return 5 // Waning gibbous
	case lunarDay <= 23:
		return 6 // Last quarter
	default:
		return 7 // Waning crescent
	}
}

// renderFullDetail renders the complete detail view with ALL information (for scrollable viewport)
func (m Model) renderFullDetail() string {
	lunar := calendar.GetLunarDate(m.selectedDate)
	dayCanChi := calendar.GetDayCanChi(m.selectedDate)
	nguHanh := calendar.GetNguHanh(dayCanChi)
	hoangDao := calendar.GetHoangDao(lunar.Month, dayCanChi)
	gioHoangDao := calendar.GetGioHoangDao(dayCanChi)
	gioHacDao := calendar.GetGioHacDao(dayCanChi)
	clashInfo := calendar.GetClashInfo(dayCanChi)
	directionInfo := calendar.GetDirectionInfo(dayCanChi)
	lunarInfo := calendar.GetLunarInfo(m.selectedDate)

	// Styles
	bigNumStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	subtleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	goodStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	badStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208"))

	// Weekday
	weekday := int(m.selectedDate.Weekday())
	if weekday == 0 {
		weekday = 6
	} else {
		weekday--
	}

	monthCanChi := lunarInfo.MonthGanZhi
	if lunar.IsLeapMonth {
		monthCanChi += " Nhuận"
	}

	var sb strings.Builder

	// === Dương lịch ===
	sb.WriteString(titleStyle.Render("Dương lịch") + "\n")
	sb.WriteString(normalStyle.Render(dayNamesFull[weekday]) + "\n")
	sb.WriteString(bigNumStyle.Render(fmt.Sprintf("%d", m.selectedDate.Day())) + " ")
	sb.WriteString(subtleStyle.Render(fmt.Sprintf("Th.%d/%d", m.selectedDate.Month(), m.selectedDate.Year())))
	sb.WriteString("\n\n")

	// === Âm lịch + Ngày Can Chi (compact) ===
	phaseIdx := getMoonPhaseIndex(lunar.Day)
	yinYangSymbol := "+"
	if nguHanh.YinYang == "Âm" {
		yinYangSymbol = "-"
	}
	sb.WriteString(titleStyle.Render("Âm lịch") + " " + moonEmojis[phaseIdx] + "\n")
	sb.WriteString(normalStyle.Render(dayCanChi.CanChi) + " ")
	sb.WriteString(subtleStyle.Render(nguHanh.Symbol+yinYangSymbol) + "\n")
	sb.WriteString(subtleStyle.Render(nguHanh.Element+" · "+calendar.GetNapAm(dayCanChi)) + "\n")
	sb.WriteString(bigNumStyle.Render(fmt.Sprintf("%d", lunar.Day)) + " ")
	sb.WriteString(subtleStyle.Render(monthCanChi+" ("+lunar.CanChi+")") + "\n")

	// Special days
	if lunar.Day == 1 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Mùng Một") + "\n")
	} else if lunar.Day == 15 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Rằm") + "\n")
	} else if lunar.Day == 30 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Ba mươi") + "\n")
	}

	// === Hoàng Đạo ===
	sb.WriteString("\n")
	if hoangDao.IsHoangDao {
		sb.WriteString(goodStyle.Render("Hoàng Đạo ✓ "+hoangDao.Name) + "\n")
	} else {
		sb.WriteString(badStyle.Render("Hắc Đạo ─ "+hoangDao.Name) + "\n")
	}

	// === Xung (Clash animal) ===
	sb.WriteString(warnStyle.Render(fmt.Sprintf("Xung: %s", clashInfo.ClashAnimal)) + "\n")

	// === Hướng xuất hành (Travel Directions) ===
	sb.WriteString("\n")
	sb.WriteString(titleStyle.Render("Hướng xuất hành") + "\n")
	sb.WriteString(subtleStyle.Render(fmt.Sprintf("Hỷ Thần: %s", directionInfo.GodOfJoy)) + "\n")
	sb.WriteString(subtleStyle.Render(fmt.Sprintf("Phúc Thần: %s", directionInfo.GodOfHappiness)) + "\n")
	sb.WriteString(subtleStyle.Render(fmt.Sprintf("Tài Thần: %s", directionInfo.GodOfWealth)) + "\n")
	sb.WriteString(warnStyle.Render(fmt.Sprintf("Sát: %s (tránh)", directionInfo.EvilDir)) + "\n")

	// === Giờ Hoàng Đạo ===
	sb.WriteString("\n")
	sb.WriteString(titleStyle.Render("Giờ Hoàng Đạo") + " " + goodStyle.Render("(tốt)") + "\n")
	for _, gio := range gioHoangDao {
		sb.WriteString(goodStyle.Render(fmt.Sprintf("• %s %s", gio.Branch, gio.TimeRange)) + "\n")
	}

	// === Giờ Hắc Đạo ===
	sb.WriteString("\n")
	sb.WriteString(titleStyle.Render("Giờ Hắc Đạo") + " " + badStyle.Render("(xấu)") + "\n")
	for _, gio := range gioHacDao {
		sb.WriteString(badStyle.Render(fmt.Sprintf("• %s %s", gio.Branch, gio.TimeRange)) + "\n")
	}

	// === Nên làm (宜) - Show ALL ===
	if len(lunarInfo.Yi) > 0 {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Nên làm") + "\n")
		for _, activity := range lunarInfo.Yi {
			sb.WriteString(goodStyle.Render(fmt.Sprintf("• %s", activity)) + "\n")
		}
	}

	// === Không nên (忌) - Show ALL ===
	if len(lunarInfo.Ji) > 0 {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Không nên") + "\n")
		for _, activity := range lunarInfo.Ji {
			sb.WriteString(badStyle.Render(fmt.Sprintf("• %s", activity)) + "\n")
		}
	}

	// === Cát Thần (Auspicious spirits) ===
	if len(lunarInfo.JiShen) > 0 {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Cát Thần") + "\n")
		for _, spirit := range lunarInfo.JiShen {
			sb.WriteString(goodStyle.Render(fmt.Sprintf("• %s", spirit)) + "\n")
		}
	}

	// === Hung Thần (Inauspicious spirits) ===
	if len(lunarInfo.XiongSha) > 0 {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Hung Thần") + "\n")
		for _, spirit := range lunarInfo.XiongSha {
			sb.WriteString(badStyle.Render(fmt.Sprintf("• %s", spirit)) + "\n")
		}
	}

	return sb.String()
}

// Run starts the TUI
func Run() error {
	p := tea.NewProgram(NewModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
