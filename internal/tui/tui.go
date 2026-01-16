package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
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
var elementEmojis = []string{"🌳", "🔥", "🌍", "🪙", "💧"}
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
			Padding(1, 2)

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
	minHeightFull   = 25 // Full layout with all details
	minHeightMedium = 18 // Compact: no Giờ Hoàng Đạo, tighter spacing
)

// HeightMode for vertical responsiveness
type HeightMode int

const (
	HeightFull   HeightMode = iota // All details shown
	HeightMedium                   // Reduced spacing, hide some details
	HeightSmall                    // Minimal info only
)

// Model is the Bubbletea model
type Model struct {
	selectedDate  time.Time
	today         time.Time
	viewMode      ViewMode
	keys          keyMap
	width         int
	height        int
	showHelp      bool       // Toggle full help display
	singleDayView bool       // Force single day view (user toggled)
	layoutMode    LayoutMode // Current layout based on width
	heightMode    HeightMode // Current height mode for vertical space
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
	} else if m.height >= minHeightMedium {
		m.heightMode = HeightMedium
	} else {
		m.heightMode = HeightSmall
	}
}

// Update implements tea.Model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateLayoutMode()

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			// In single day view, q goes back to calendar; otherwise quit
			if m.singleDayView {
				m.singleDayView = false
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
				m.updateLayoutMode()
			}

		case msg.String() == "backspace" || msg.String() == "delete":
			// Exit single day view
			if m.singleDayView {
				m.singleDayView = false
				m.updateLayoutMode()
			}

		case msg.String() == "esc":
			// Escape closes help or exits single day view
			if m.showHelp {
				m.showHelp = false
			} else if m.singleDayView {
				m.singleDayView = false
				m.updateLayoutMode()
			}

		case key.Matches(msg, m.keys.Left):
			m.selectedDate = m.selectedDate.AddDate(0, 0, -1)

		case key.Matches(msg, m.keys.Right):
			m.selectedDate = m.selectedDate.AddDate(0, 0, 1)

		case key.Matches(msg, m.keys.Up):
			m.selectedDate = m.selectedDate.AddDate(0, 0, -7)

		case key.Matches(msg, m.keys.Down):
			m.selectedDate = m.selectedDate.AddDate(0, 0, 7)

		case key.Matches(msg, m.keys.PrevMonth):
			m.selectedDate = m.selectedDate.AddDate(0, -1, 0)

		case key.Matches(msg, m.keys.NextMonth):
			m.selectedDate = m.selectedDate.AddDate(0, 1, 0)

		case key.Matches(msg, m.keys.Today):
			m.selectedDate = m.today

		case key.Matches(msg, m.keys.ViewMode):
			m.viewMode = (m.viewMode + 1) % ViewModeCount

		case key.Matches(msg, m.keys.FirstDay):
			m.selectedDate = time.Date(m.selectedDate.Year(), m.selectedDate.Month(), 1, 0, 0, 0, 0, time.Local)

		case key.Matches(msg, m.keys.LastDay):
			// Go to first day of next month, then back one day
			nextMonth := m.selectedDate.AddDate(0, 1, 0)
			m.selectedDate = time.Date(nextMonth.Year(), nextMonth.Month(), 1, 0, 0, 0, 0, time.Local).AddDate(0, 0, -1)
		}
	}

	return m, nil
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
		// Detail only (single day view)
		detailView := m.renderDetail()
		content = detailBoxStyle.Render(detailView)
	}

	// Help section - adjust based on height
	var helpView string
	if m.showHelp && m.heightMode != HeightSmall {
		// Full help overlay
		helpLines := []string{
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
			"│  ⌫/Esc    Quay lại lịch             │",
			"│  q        Thoát                     │",
			"├─────────────────────────────────────┤",
			fmt.Sprintf("│  View: %-28s │", viewModeNames[m.viewMode]),
			"╰─────────────────────────────────────╯",
		}
		helpView = helpStyle.Render(strings.Join(helpLines, "\n"))
	} else if m.heightMode == HeightSmall {
		// Ultra-minimal: just essential keys
		helpView = helpStyle.Render("hjkl nav  ? help  q quit")
	} else {
		// Minimal help indicator
		statusLine := fmt.Sprintf("View: %s", viewModeNames[m.viewMode])
		if m.singleDayView {
			statusLine += "  ⌫ quay lại"
		} else if m.layoutMode == LayoutCompact {
			statusLine += "  ↵ chi tiết"
		}
		helpView = helpStyle.Render(statusLine + "  ? trợ giúp  q thoát")
	}

	// Reduce spacing in small height
	if m.heightMode == HeightSmall {
		return lipgloss.JoinVertical(lipgloss.Left, content, helpView)
	}
	return lipgloss.JoinVertical(lipgloss.Left, content, "", helpView)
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

	// Styles
	bigNumStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	subtleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	goodStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	badStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))

	// Weekday
	weekday := int(m.selectedDate.Weekday())
	if weekday == 0 {
		weekday = 6
	} else {
		weekday--
	}

	lunarMonthStr := lunarMonthNames[lunar.Month]
	if lunar.IsLeapMonth {
		lunarMonthStr += " Nhuận"
	}

	// Single day view with wider layout - use two columns
	if m.singleDayView && m.width >= 50 {
		return m.renderDetailWide(lunar, dayCanChi, nguHanh, hoangDao, gioHoangDao, weekday, lunarMonthStr)
	}

	var sb strings.Builder

	// HeightSmall and NOT in singleDayView: Ultra-compact
	if m.heightMode == HeightSmall && !m.singleDayView {
		// Line 1: Date info
		sb.WriteString(normalStyle.Render(dayNamesFull[weekday]) + " ")
		sb.WriteString(bigNumStyle.Render(fmt.Sprintf("%d/%d/%d", m.selectedDate.Day(), m.selectedDate.Month(), m.selectedDate.Year())))
		sb.WriteString("\n")

		// Line 2: Lunar info
		sb.WriteString(subtleStyle.Render(fmt.Sprintf("Âm: %d Th.%s %s", lunar.Day, lunarMonthStr, lunar.CanChi)))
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

	// Determine if we should show full content (singleDayView always shows full)
	showFull := m.heightMode == HeightFull || m.singleDayView
	showMedium := m.heightMode == HeightMedium && !m.singleDayView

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

	// === Âm lịch ===
	sb.WriteString(titleStyle.Render("Âm lịch") + "\n")
	sb.WriteString(bigNumStyle.Render(fmt.Sprintf("%d", lunar.Day)) + " ")
	sb.WriteString(subtleStyle.Render("Th."+lunarMonthStr) + "\n")
	sb.WriteString(subtleStyle.Render("Năm "+lunar.CanChi))
	if showMedium {
		sb.WriteString("\n")
	} else {
		sb.WriteString("\n\n")
	}

	// === Ngày Can Chi ===
	sb.WriteString(titleStyle.Render("Ngày "+dayCanChi.CanChi) + "\n")
	sb.WriteString(normalStyle.Render(fmt.Sprintf("%s %s (%s)", nguHanh.Symbol, nguHanh.Element, nguHanh.YinYang)))
	if showMedium {
		sb.WriteString("\n")
	} else {
		sb.WriteString("\n\n")
	}

	// === Hoàng Đạo ===
	if hoangDao.IsHoangDao {
		sb.WriteString(goodStyle.Render("Hoàng Đạo ✓ "+hoangDao.Name) + "\n")
	} else {
		sb.WriteString(badStyle.Render("Hắc Đạo ─ "+hoangDao.Name) + "\n")
	}

	// Moon phase
	if showFull {
		phaseIdx := getMoonPhaseIndex(lunar.Day)
		sb.WriteString(subtleStyle.Render(moonEmojis[phaseIdx]+" "+moonPhaseNames[phaseIdx]) + "\n")
	}

	// Special days
	if lunar.Day == 1 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Mùng Một") + "\n")
	} else if lunar.Day == 15 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Rằm") + "\n")
	} else if lunar.Day == 30 {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Render("★ Ba mươi") + "\n")
	}

	// === Giờ Hoàng Đạo ===
	if showFull {
		sb.WriteString("\n")
		sb.WriteString(titleStyle.Render("Giờ Hoàng Đạo") + "\n")
		for i := 0; i < 6; i += 2 {
			line := fmt.Sprintf("%s %s • %s %s",
				gioHoangDao[i].Branch, gioHoangDao[i].TimeRange,
				gioHoangDao[i+1].Branch, gioHoangDao[i+1].TimeRange)
			sb.WriteString(subtleStyle.Render(line) + "\n")
		}
	}

	return sb.String()
}

// renderDetailWide renders detail in a two-column layout for single day view
func (m Model) renderDetailWide(lunar calendar.LunarDate, dayCanChi calendar.DayCanChi, nguHanh calendar.NguHanh, hoangDao calendar.HoangDao, gioHoangDao []calendar.GioHoangDao, weekday int, lunarMonthStr string) string {
	// Styles
	bigNumStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	subtleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	goodStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	badStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))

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
		leftCol.WriteString("\n\n")
	}

	if hoangDao.IsHoangDao {
		leftCol.WriteString(goodStyle.Render("Hoàng Đạo ✓ "+hoangDao.Name) + "\n")
	} else {
		leftCol.WriteString(badStyle.Render("Hắc Đạo ─ "+hoangDao.Name) + "\n")
	}

	// Build right column (Âm lịch + Moon + Giờ Hoàng Đạo)
	var rightCol strings.Builder
	rightCol.WriteString(titleStyle.Render("Âm lịch") + " ")
	rightCol.WriteString(subtleStyle.Render("Năm "+lunar.CanChi) + "\n")
	rightCol.WriteString(bigNumStyle.Render(fmt.Sprintf("%d", lunar.Day)) + " ")
	rightCol.WriteString(subtleStyle.Render("Th."+lunarMonthStr))
	if compact {
		rightCol.WriteString("\n")
	} else {
		rightCol.WriteString("\n\n")
	}

	phaseIdx := getMoonPhaseIndex(lunar.Day)
	rightCol.WriteString(subtleStyle.Render(moonEmojis[phaseIdx]+" "+moonPhaseNames[phaseIdx]) + "\n")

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

// Run starts the TUI
func Run() error {
	p := tea.NewProgram(NewModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
