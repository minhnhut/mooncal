package calendar

import "math"

// Vietnamese lunar calendar conversion, after Hồ Ngọc Đức's algorithm
// (https://www.informatik.uni-leipzig.de/~duc/amlich/), based on Jean Meeus,
// "Astronomical Algorithms".
//
// The rules match the Chinese calendar, but new moons and solar terms are timed
// in UTC+7 rather than UTC+8, so the two calendars sometimes differ (for example,
// Tết 2007 and 2030 fall one day earlier in Vietnam).

const (
	vnTimeZone    = 7.0             // hours ahead of UTC
	synodicMonth  = 29.530588853    // mean length of a lunar month, in days
	firstNewMoon  = 2415021.0769987 // Julian date of the new moon of 1 Jan 1900
	degreesToRads = math.Pi / 180
)

// mod returns a modulo n, always in [0, n)
func mod(a, n int) int {
	return ((a % n) + n) % n
}

// julianDay returns the Julian day number of a Gregorian date
func julianDay(year, month, day int) int {
	a := (14 - month) / 12
	y := year + 4800 - a
	m := month + 12*a - 3
	return day + (153*m+2)/5 + 365*y + y/4 - y/100 + y/400 - 32045
}

// newMoonDay returns the local Julian day of the k-th new moon after 1 Jan 1900
func newMoonDay(k int) int {
	n := float64(k)
	t := n / 1236.85 // Julian centuries since 1900
	t2 := t * t
	t3 := t2 * t
	sin := func(degrees float64) float64 { return math.Sin(degrees * degreesToRads) }

	jd := 2415020.75933 + 29.53058868*n + 0.0001178*t2 - 0.000000155*t3
	jd += 0.00033 * sin(166.56+132.87*t-0.009173*t2)
	sun := 359.2242 + 29.10535608*n - 0.0000333*t2 - 0.00000347*t3    // Sun's mean anomaly
	moon := 306.0253 + 385.81691806*n + 0.0107306*t2 + 0.00001236*t3  // Moon's mean anomaly
	latArg := 21.2964 + 390.67050646*n - 0.0016528*t2 - 0.00000239*t3 // Moon's argument of latitude

	jd += (0.1734-0.000393*t)*sin(sun) + 0.0021*sin(2*sun)
	jd += -0.4068*sin(moon) + 0.0161*sin(2*moon) - 0.0004*sin(3*moon)
	jd += 0.0104*sin(2*latArg) - 0.0051*sin(sun+moon) - 0.0074*sin(sun-moon)
	jd += 0.0004*sin(2*latArg+sun) - 0.0004*sin(2*latArg-sun) - 0.0006*sin(2*latArg+moon)
	jd += 0.0010*sin(2*latArg-moon) + 0.0005*sin(2*moon+sun)

	// Dynamical time to universal time
	var deltaT float64
	if t < -11 {
		deltaT = 0.001 + 0.000839*t + 0.0002261*t2 - 0.00000845*t3 - 0.000000081*t*t3
	} else {
		deltaT = -0.000278 + 0.000265*t + 0.000262*t2
	}
	return int(math.Floor(jd - deltaT + 0.5 + vnTimeZone/24))
}

// sunSector returns which 30° sector of the ecliptic (0-11) the Sun is in at
// local midnight starting the given Julian day. Sector 9 starts at Đông chí.
func sunSector(jdn int) int {
	t := (float64(jdn) - 2451545.5 - vnTimeZone/24) / 36525
	t2 := t * t
	m := (357.52910 + 35999.05030*t - 0.0001559*t2 - 0.00000048*t*t2) * degreesToRads
	l := 280.46645 + 36000.76983*t + 0.0003032*t2
	l += (1.914600 - 0.004817*t - 0.000014*t2) * math.Sin(m)
	l += (0.019993-0.000101*t)*math.Sin(2*m) + 0.000290*math.Sin(3*m)
	l = math.Mod(l, 360)
	if l < 0 {
		l += 360
	}
	return int(l/30) % 12
}

// month11Start returns the first day of the lunar month containing Đông chí
// (winter solstice), which is always month 11
func month11Start(year int) int {
	k := int(math.Floor((float64(julianDay(year, 12, 31)) - 2415021) / synodicMonth))
	start := newMoonDay(k)
	if sunSector(start) >= 9 {
		start = newMoonDay(k - 1)
	}
	return start
}

// leapMonthOffset returns how many months after month 11 the leap month falls.
// It is the first month in which the Sun does not enter a new sector.
func leapMonthOffset(month11 int) int {
	k := int(math.Floor((float64(month11)-firstNewMoon)/synodicMonth + 0.5))
	i := 1
	sector := sunSector(newMoonDay(k + i))
	for {
		last := sector
		i++
		sector = sunSector(newMoonDay(k + i))
		if sector == last || i >= 14 {
			return i - 1
		}
	}
}

// solarToLunar converts a Gregorian date to a Vietnamese lunar date
func solarToLunar(year, month, day int) (lunarYear, lunarMonth, lunarDay int, isLeap bool) {
	jdn := julianDay(year, month, day)

	// Find the new moon that starts this lunar month
	k := int(math.Floor((float64(jdn)-firstNewMoon)/synodicMonth)) + 1
	monthStart := newMoonDay(k)
	for monthStart > jdn {
		k--
		monthStart = newMoonDay(k)
	}

	// Find the two month 11s around it: prev11 < monthStart <= next11
	prev11 := month11Start(year)
	next11 := prev11
	if prev11 >= monthStart {
		lunarYear = year
		prev11 = month11Start(year - 1)
	} else {
		lunarYear = year + 1
		next11 = month11Start(year + 1)
	}

	offset := (monthStart - prev11) / 29
	lunarMonth = offset + 11
	if next11-prev11 > 365 { // 13 months, so one of them is a leap month
		leapOffset := leapMonthOffset(prev11)
		if offset >= leapOffset {
			lunarMonth--
			isLeap = offset == leapOffset
		}
	}
	if lunarMonth > 12 {
		lunarMonth -= 12
	}
	if lunarMonth >= 11 && offset < 4 {
		lunarYear--
	}
	return lunarYear, lunarMonth, jdn - monthStart + 1, isLeap
}
