# mooncal - Lịch Âm Việt Nam

A terminal-based Vietnamese lunar calendar (Âm lịch) with an interactive TUI and vim-style keybindings.

## Features

- Interactive TUI with calendar and date details side-by-side
- Vim-style navigation (h/j/k/l)
- Display both Gregorian and lunar dates
- Vietnamese Can Chi year names (Giáp Tý, Ất Sửu, ...)
- **Multiple view modes:**
  - Ngày Âm (Lunar day numbers)
  - Trăng (Moon phase emoji)
  - Ngũ Hành (Five Elements: 🌳🔥🌍🪙💧)
  - Hoàng Đạo (Auspicious/Inauspicious days)
- Daily Can Chi (Ngày Giáp Tý, Ất Sửu, ...)
- Hoàng Đạo / Hắc Đạo indicator
- Print mode for non-interactive use

## Installation

```bash
# Clone the repository
git clone https://github.com/minhnhut/mooncal.git
cd mooncal

# Build
go build -o mooncal

# Optional: Install to PATH
sudo mv mooncal /usr/local/bin/
```

## Usage

### TUI Mode (default)

Simply run `mooncal` to enter interactive mode:

```bash
mooncal
```

```
╭────────────────────────────────╮  ╭───────────────────────────╮
│   Tháng 1, 2026 (Năm Ất Tỵ)    │  │ Dương lịch                │
│                                │  │ Thứ Năm                   │
│  T2  T3  T4  T5  T6  T7  CN    │  │ 16/01/2026                │
│               1   2   3   4    │  │                           │
│              13  14  15  16    │  │ Âm lịch                   │
│                                │  │ Ngày 17 Tháng Chạp        │
│   5   6   7   8   9  10  11    │  │ Năm Ất Tỵ                 │
│  17  18  19  20  21  22  23    │  │                           │
│                                │  │ Ngày Can Chi              │
│  12  13  14  15 [16] 17  18    │  │ Ngày Giáp Tý              │
│  24  25  26  27  28  29  30    │  │                           │
╰────────────────────────────────╯  │ Ngũ Hành                  │
                                    │ 🌳 Mộc (Dương)            │
View: Ngày Âm (v để đổi)            │                           │
                                    │ Hoàng Đạo ✓ Tốt           │
                                    │ Thanh Long                │
                                    ╰───────────────────────────╯
```

### View Modes

Press `v` or `Tab` to cycle through view modes:

| Mode | Display | Description |
|------|---------|-------------|
| Ngày Âm | `13 14 15 16` | Lunar day numbers |
| Trăng | `🌔 🌔 🌕 🌕` | Moon phase emoji |
| Ngũ Hành | `🌳 🔥 🌍 🪙 💧` | Five Elements |
| Hoàng Đạo | `✓ · ✓ ·` | Auspicious (✓) / Inauspicious (·) |

### Keybindings

| Key | Action |
|-----|--------|
| `h` / `←` | Ngày trước |
| `l` / `→` | Ngày sau |
| `k` / `↑` | Tuần trước |
| `j` / `↓` | Tuần sau |
| `H` / `[` | Tháng trước |
| `L` / `]` | Tháng sau |
| `g` | Đầu tháng |
| `G` | Cuối tháng |
| `t` | Về hôm nay |
| `v` / `Tab` | Đổi chế độ xem |
| `Enter` | Xem chi tiết ngày |
| `⌫` / `Esc` | Quay lại lịch |
| `?` | Hiện/ẩn trợ giúp |
| `q` | Thoát |

### Responsive Layout

The TUI automatically adapts to your terminal size:

**Width:**
- **Full layout** (≥65 cols): Calendar + Detail side by side
- **Compact layout** (≥35 cols): Calendar only, press `Enter` to see details
- **Single day view** (<35 cols): Detail panel only

**Height:**
- **Full height** (≥25 rows): All details including Giờ Hoàng Đạo
- **Medium height** (18-24 rows): Reduced spacing, no Giờ Hoàng Đạo
- **Small height** (<18 rows): Calendar shows Gregorian only, minimal detail

Press `?` to toggle the full help panel at any time.

### Print Mode

Use `-p` flag for non-interactive output (like traditional `cal`):

```bash
# Print current month
mooncal -p

# Print specific month/year
mooncal -p 1 2026

# Print full year
mooncal -p -y 2026

# Print 3 months (previous, current, next)
mooncal -p -3

# Print with moon phase emoji
mooncal -p -e

# Print lunar dates only
mooncal -p -l
```

Example output:

```
      Tháng 1, 2026 (Năm Ất Tỵ)
 T2  T3  T4  T5  T6  T7  CN
              1   2   3   4
             13  14  15  16

  5   6   7   8   9  10  11
 17  18  19  20  21  22  23

 12  13  14  15  16  17  18
 24  25  26  27  28  29  30
```

- Top row: Gregorian dates (Dương lịch)
- Bottom row: Lunar dates (Âm lịch) in cyan

## Detail Panel Information

The right panel shows detailed information for the selected date:

- **Dương lịch**: Western date and day of week
- **Âm lịch**: Lunar date, month, and year with Can Chi
- **Ngày Can Chi**: Daily Can Chi (60-day cycle)
- **Ngũ Hành**: Five Elements (Mộc/Hỏa/Thổ/Kim/Thủy) with Âm/Dương
- **Hoàng Đạo / Hắc Đạo**: Auspicious or inauspicious day indicator
- **Trăng**: Moon phase with emoji

## Options

```
-p        Print mode (no TUI)
-y        Show full year (with -p)
-3        Show 3 months (with -p)
-e        Show moon phase emoji (with -p)
-l        Show lunar dates only (with -p)
-h        Show help
-v        Show version
```

## Dependencies

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions
- [Carbon](https://github.com/golang-module/carbon) - Lunar calendar conversion

## License

MIT
