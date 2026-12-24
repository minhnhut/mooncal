# CLAUDE.md - Project Context for Claude

## Project Overview

**mooncal** is a Vietnamese lunar calendar (Âm lịch) terminal application written in Go. It's similar to the Unix `cal` command but displays lunar calendar information with Vietnamese Can Chi (干支) calculations.

## Tech Stack

- **Language:** Go 1.23+
- **TUI Framework:** [Bubbletea](https://github.com/charmbracelet/bubbletea) + [Lipgloss](https://github.com/charmbracelet/lipgloss)
- **Lunar Calendar:** own Vietnamese (UTC+7) conversion in `vietnamese.go`; [lunar-go](https://github.com/6tail/lunar-go) for almanac activities and spirits

## Project Structure

```
mooncal/
├── main.go                     # CLI entry point, flag parsing
├── internal/
│   ├── calendar/
│   │   ├── calendar.go         # Month grid generation
│   │   └── lunar.go            # Lunar calculations, Can Chi, Ngũ Hành, Hoàng Đạo
│   ├── display/
│   │   └── display.go          # Print mode formatting (-p flag)
│   └── tui/
│       └── tui.go              # Interactive TUI (Bubbletea model)
├── go.mod
├── go.sum
├── README.md
└── LICENSE
```

## Key Concepts (Vietnamese Lunar Calendar)

- **Âm lịch**: Vietnamese/Chinese lunar calendar
- **Can Chi (干支)**: Sexagenary cycle (60-year/day cycle)
  - **Thiên Can**: 10 Heavenly Stems (Giáp, Ất, Bính, Đinh, Mậu, Kỷ, Canh, Tân, Nhâm, Quý)
  - **Địa Chi**: 12 Earthly Branches (Tý, Sửu, Dần, Mão, Thìn, Tỵ, Ngọ, Mùi, Thân, Dậu, Tuất, Hợi)
- **Ngũ Hành**: Five Elements (Mộc, Hỏa, Thổ, Kim, Thủy)
- **Hoàng Đạo / Hắc Đạo**: Auspicious / Inauspicious days
- **Giờ Hoàng Đạo**: Auspicious hours (6 good hours per day based on day's earthly branch)

## Commands

```bash
# Build
go build -o mooncal

# Run TUI (interactive mode)
./mooncal

# Print month calendar
./mooncal -p              # Current month
./mooncal -p 1 2026       # January 2026
./mooncal -p -e           # With moon phase emoji
./mooncal -p -l           # Lunar days only
./mooncal -p -y 2026      # Full year
./mooncal -p -3           # 3 months

# Current day info (for tmux/statusline)
./mooncal -c              # Full: 🌔 17/Chạp Giáp_Tý ✓
./mooncal -c -d           # Lunar day only: 17
./mooncal -c -m           # Moon emoji only: 🌔
./mooncal -c -s           # Hoàng Đạo status: ✓ or ─
./mooncal -c -k           # Can Chi: Giáp Tý
./mooncal -c -m -d        # Combine: 🌔 17

# Help
./mooncal -h
```

## Tmux Integration

Example tmux statusline config:
```bash
# In ~/.tmux.conf
set -g status-right "#(mooncal -c -m) #(mooncal -c -d)"
# Or full info:
set -g status-right "#(mooncal -c)"
```

## TUI Keybindings

| Key | Action |
|-----|--------|
| `h/l` | Previous/next day |
| `j/k` | Next/previous week |
| `H/L` or `[/]` | Previous/next month |
| `g/G` | First/last day of month |
| `t` | Go to today |
| `v/Tab` | Cycle view mode (Lunar day → Moon phase → Ngũ Hành → Hoàng Đạo) |
| `Enter` | Open detail view |
| `q/Esc/Backspace` | Back (from detail) or quit |
| `?` | Toggle help |

## Responsive Layout

The TUI adapts to terminal size:

**Width:**
- ≥65 cols: Full layout (Calendar + Detail side by side)
- 35-64 cols: Compact (Calendar only, Enter for detail)
- <35 cols: Single day view (Detail only)

**Height:**
- ≥25 rows: Full details with Giờ Hoàng Đạo
- 18-24 rows: Medium (no Giờ Hoàng Đạo, tighter spacing)
- <18 rows: Small (Gregorian only in calendar, minimal detail)

## Code Conventions

- Vietnamese for user-facing strings (UI text, help, labels)
- English for code comments and variable names
- Week starts on Monday (Vietnamese convention)
- Timezone: Local time for all date calculations

## Important Implementation Details

1. **Day Can Chi calculation** (`lunar.go:GetDayCanChi`):
   - Uses reference date: Jan 1, 2000 = Mậu Ngọ (index 54 in 60-day cycle)
   - Both dates normalized to UTC for accurate day difference calculation

2. **Hoàng Đạo calculation** (`lunar.go:GetHoangDao`):
   - Based on lunar month and day's earthly branch
   - Uses traditional 12 Hoàng Đạo/Hắc Đạo names

3. **Giờ Hoàng Đạo** (`lunar.go:GetGioHoangDao`):
   - 6 auspicious hours per day
   - Pattern based on day's earthly branch index

## Testing

Currently no automated tests. Manual testing recommended:
- Test different terminal sizes for responsive layout
- Verify Can Chi calculations against known dates
- Check lunar date conversion accuracy
