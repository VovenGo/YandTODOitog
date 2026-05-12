package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

const maxSearchDays = 366 * 5

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод запроса не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	now, err := parseNow(r.FormValue("now"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(err.Error()))
		return
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(err.Error()))
		return
	}

	_, _ = w.Write([]byte(next))
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(repeat) == "" {
		return "", errors.New("не указано правило повторения")
	}

	now = dateOnly(now)
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("не указано правило повторения")
	}

	switch parts[0] {
	case "d":
		return nextByDays(date, now, parts)
	case "y":
		return nextByYears(date, now, parts)
	case "w":
		return nextByWeekdays(date, now, parts)
	case "m":
		return nextByMonthDays(date, now, parts)
	default:
		return "", fmt.Errorf("неизвестное правило повторения: %s", repeat)
	}
}

func parseNow(value string) (time.Time, error) {
	if value == "" {
		return time.Now(), nil
	}
	return time.Parse(DateFormat, value)
}

func nextByDays(date time.Time, now time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("для правила d нужно указать количество дней")
	}

	interval, err := strconv.Atoi(parts[1])
	if err != nil || interval < 1 || interval > 400 {
		return "", errors.New("количество дней должно быть числом от 1 до 400")
	}

	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func nextByYears(date time.Time, now time.Time, parts []string) (string, error) {
	if len(parts) != 1 {
		return "", errors.New("для ежегодного повтора нужно указать только y")
	}

	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func nextByWeekdays(date time.Time, now time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("для правила w нужно указать дни недели")
	}

	weekdays, err := parseWeekdays(parts[1])
	if err != nil {
		return "", err
	}

	if now.After(date) {
		date = now
	}

	for i := 0; i < maxSearchDays; i++ {
		date = date.AddDate(0, 0, 1)
		if weekdays[weekdayNumber(date)] && afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}

	return "", errors.New("не удалось найти следующую дату по дням недели")
}

func nextByMonthDays(date time.Time, now time.Time, parts []string) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", errors.New("для правила m нужно указать дни месяца и, при необходимости, месяцы")
	}

	days, lastDay, preLastDay, err := parseMonthDays(parts[1])
	if err != nil {
		return "", err
	}

	months := allMonths()
	if len(parts) == 3 {
		months, err = parseMonths(parts[2])
		if err != nil {
			return "", err
		}
	}

	if now.After(date) {
		date = now
	}

	for i := 0; i < maxSearchDays; i++ {
		date = date.AddDate(0, 0, 1)
		if !months[int(date.Month())] || !afterNow(date, now) {
			continue
		}

		day := date.Day()
		last := daysInMonth(date)
		if days[day] || lastDay && day == last || preLastDay && day == last-1 {
			return date.Format(DateFormat), nil
		}
	}

	return "", errors.New("не удалось найти следующую дату по дням месяца")
}

func parseWeekdays(value string) ([8]bool, error) {
	var weekdays [8]bool
	items := strings.Split(value, ",")
	for _, item := range items {
		n, err := strconv.Atoi(item)
		if err != nil || n < 1 || n > 7 {
			return weekdays, errors.New("день недели должен быть числом от 1 до 7")
		}
		weekdays[n] = true
	}
	return weekdays, nil
}

func parseMonthDays(value string) ([32]bool, bool, bool, error) {
	var days [32]bool
	var lastDay bool
	var preLastDay bool

	items := strings.Split(value, ",")
	for _, item := range items {
		n, err := strconv.Atoi(item)
		if err != nil {
			return days, false, false, errors.New("день месяца указан неправильно")
		}

		switch {
		case n >= 1 && n <= 31:
			days[n] = true
		case n == -1:
			lastDay = true
		case n == -2:
			preLastDay = true
		default:
			return days, false, false, errors.New("день месяца должен быть от 1 до 31, -1 или -2")
		}
	}

	return days, lastDay, preLastDay, nil
}

func parseMonths(value string) ([13]bool, error) {
	var months [13]bool
	items := strings.Split(value, ",")
	for _, item := range items {
		n, err := strconv.Atoi(item)
		if err != nil || n < 1 || n > 12 {
			return months, errors.New("месяц должен быть числом от 1 до 12")
		}
		months[n] = true
	}
	return months, nil
}

func allMonths() [13]bool {
	var months [13]bool
	for i := 1; i <= 12; i++ {
		months[i] = true
	}
	return months
}

func weekdayNumber(date time.Time) int {
	weekday := int(date.Weekday())
	if weekday == 0 {
		return 7
	}
	return weekday
}

func daysInMonth(date time.Time) int {
	return time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func dateOnly(date time.Time) time.Time {
	parsed, err := time.Parse(DateFormat, date.Format(DateFormat))
	if err != nil {
		return date
	}
	return parsed
}

func afterNow(date time.Time, now time.Time) bool {
	return date.After(dateOnly(now))
}
