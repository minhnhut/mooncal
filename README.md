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

### Homebrew

```bash
brew install minhnhut/mooncal/mooncal
```

### From source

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

### Current Day Mode (for tmux/statusline)

Use `-c` flag for quick status line output:

```bash
# Full info
mooncal -c
# Output: 🌑 29/Một Tân Mão ─ Xung:Dậu Sát:Tây

# Individual components (can combine)
mooncal -c -m        # Moon emoji only: 🌑
mooncal -c -d        # Lunar day only: 29
mooncal -c -k        # Can Chi only: Tân Mão
mooncal -c -s        # Hoàng Đạo status: ✓ or ─
mooncal -c -m -d     # Combined: 🌑 29
```

**tmux example:**
```bash
# In .tmux.conf
set -g status-right "#(mooncal -c -m -d)"
```

## Detail Panel Information

The right panel shows detailed information for the selected date:

- **Dương lịch**: Western date and day of week
- **Âm lịch**: Lunar date, month, and year with Can Chi
- **Ngày Can Chi**: Daily Can Chi (60-day cycle)
- **Ngũ Hành**: Five Elements (Mộc/Hỏa/Thổ/Kim/Thủy) with Âm/Dương, from the day's stem
- **Nạp âm** (納音): Element of the full Can Chi pair, e.g. Lộ Bàng Thổ for Tân Mùi
- **Hoàng Đạo / Hắc Đạo**: Auspicious or inauspicious day indicator
- **Xung**: Clash animal (con giáp xung khắc)
- **Hướng xuất hành**: Travel directions
  - Hỷ Thần (喜神): God of Joy direction
  - Phúc Thần (福神): God of Happiness direction
  - Tài Thần (財神): God of Wealth direction
  - Sát (煞): Evil direction to avoid
- **Giờ Hoàng Đạo**: Auspicious hours
- **Trăng**: Moon phase with emoji

## Calculation Rules

All calculations follow traditional Chinese/Vietnamese almanac formulas.

### Xung (沖) - Clash Animal

The clash animal is the zodiac sign directly opposite (6 positions apart):

```
Clash = (Branch Index + 6) mod 12
```

| Day Branch | Clash Animal |
|------------|--------------|
| Tý (0) | Ngọ (6) |
| Sửu (1) | Mùi (7) |
| Dần (2) | Thân (8) |
| Mão (3) | Dậu (9) |
| ... | ... |

### Sát (煞) - Evil Direction

Based on the day's earthly branch group:

| Branch Group | Sát Direction |
|--------------|---------------|
| Tỵ, Dậu, Sửu (5, 9, 1) | Đông (East) |
| Hợi, Mão, Mùi (11, 3, 7) | Tây (West) |
| Thân, Tý, Thìn (8, 0, 4) | Nam (South) |
| Dần, Ngọ, Tuất (2, 6, 10) | Bắc (North) |

### Hỷ Thần (喜神) - God of Joy

Formula: *"甲己在艮乙庚乾，丙辛坤位喜神安；丁壬本在离宫坐，戊癸原来在巽间"*

| Day Stem | Direction |
|----------|-----------|
| Giáp (0), Kỷ (5) | Đông Bắc (Northeast) |
| Ất (1), Canh (6) | Tây Bắc (Northwest) |
| Bính (2), Tân (7) | Tây Nam (Southwest) |
| Đinh (3), Nhâm (8) | Nam (South) |
| Mậu (4), Quý (9) | Đông Nam (Southeast) |

### Phúc Thần (福神) - God of Happiness

Formula: *"甲己正北是福神，丙辛西北乾宫存。乙庚坤位戊癸艮，丁壬巽上妙追寻"*

| Day Stem | Direction |
|----------|-----------|
| Giáp (0), Kỷ (5) | Bắc (North) |
| Bính (2), Tân (7) | Tây Bắc (Northwest) |
| Ất (1), Canh (6) | Tây Nam (Southwest) |
| Mậu (4), Quý (9) | Đông Bắc (Northeast) |
| Đinh (3), Nhâm (8) | Đông Nam (Southeast) |

### Tài Thần (財神) - God of Wealth

The table printed in Vietnamese calendars. Chinese almanacs use other tables.

| Day Stem | Direction |
|----------|-----------|
| Giáp (0), Ất (1) | Đông Nam (Southeast) |
| Bính (2), Đinh (3) | Đông (East) |
| Mậu (4) | Bắc (North) |
| Kỷ (5) | Nam (South) |
| Canh (6), Tân (7) | Tây Nam (Southwest) |
| Nhâm (8) | Tây (West) |
| Quý (9) | Tây Bắc (Northwest) |

### Hoàng Đạo / Hắc Đạo

The 12-day cycle alternates between auspicious (Hoàng Đạo) and inauspicious (Hắc Đạo) days:

**Hoàng Đạo (6 auspicious):** Thanh Long, Minh Đường, Kim Quỹ, Thiên Đức, Ngọc Đường, Tư Mệnh

**Hắc Đạo (6 inauspicious):** Thiên Hình, Chu Tước, Bạch Hổ, Thiên Lao, Huyền Vũ, Câu Trần

The starting position depends on the lunar month and day's earthly branch.

## Options

```
Print mode:
  -p        Print mode (no TUI)
  -y        Show full year (with -p)
  -3        Show 3 months (with -p)
  -e        Show moon phase emoji (with -p)
  -l        Show lunar dates only (with -p)

Current day mode (for tmux/statusline):
  -c        Current day info
  -d        Lunar day only (with -c)
  -m        Moon emoji only (with -c)
  -k        Can Chi only (with -c)
  -s        Hoàng Đạo status only (with -c)

General:
  -h        Show help
  -v        Show version
```

## Dependencies

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions
- [lunar-go](https://github.com/6tail/lunar-go) - Almanac data (activities and spirits)

## License

MIT
