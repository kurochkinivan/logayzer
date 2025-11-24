package entities

import (
	"strconv"
	"time"
)

// A Weekday specifies a day of the week (Monday = 0, ...).
type Weekday int

const (
	Monday Weekday = iota
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

// String returns the English name of the day ("Monday", "Tuesday", ...).
func (d Weekday) String() string {
	if Monday <= d && d <= Sunday {
		return longDayNamesEN[d]
	}
	return "%!Weekday(" + strconv.Itoa(int(d)) + ")"
}

// StringRU returns the Russian name of the day ("Понедельник", "Вторник", ...).
func (d Weekday) StringRU() string {
	if Monday <= d && d <= Sunday {
		return longDayNamesRU[d]
	}
	return "%!Weekday(" + strconv.Itoa(int(d)) + ")"
}

func WeekdayFromTimeWeekday(wd time.Weekday) Weekday {
	switch wd {
	case time.Monday:
		return Monday
	case time.Tuesday:
		return Tuesday
	case time.Wednesday:
		return Wednesday
	case time.Thursday:
		return Thursday
	case time.Friday:
		return Friday
	case time.Saturday:
		return Saturday
	case time.Sunday:
		return Sunday
	default:
		return Weekday(-1)
	}
}

var longDayNamesRU = []string{
	"Понедельник",
	"Вторник",
	"Среда",
	"Четверг",
	"Пятница",
	"Суббота",
	"Воскресенье",
}

var longDayNamesEN = []string{
	"Monday",
	"Tuesday",
	"Wednesday",
	"Thursday",
	"Friday",
	"Saturday",
	"Sunday",
}
