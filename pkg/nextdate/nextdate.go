package nextdate

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	if len(repeat) == 0 {
		return "", errors.New("repeat пустой")
	}

	if !strings.Contains(repeat, "d") && !strings.Contains(repeat, "y") {
		return "", errors.New("Недопустимый символ")
	}

	if strings.Contains(repeat, "m") || strings.Contains(repeat, "w") {
		return "", errors.New("Неподдерживаемый формат")
	}

	splitRepeat := strings.Split(repeat, " ")
	ruleOfRepeat := splitRepeat[0]

	if len(splitRepeat) > 2 || (strings.Contains(repeat, "y") && len(splitRepeat) > 1) {
		return "", errors.New("Неподдерживаемый формат")
	}

	if strings.Contains(repeat, "d") && len(splitRepeat) == 1 {
		return "", errors.New("Неверно указан интервал")
	}

	start, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	var date time.Time
	maxDays := 400

	if ruleOfRepeat == "d" {
		days, err := strconv.Atoi(splitRepeat[1])
		if err != nil || days > maxDays {
			return "", errors.New("Недопустимый интервал")
		}
		date = start
		for {
			date = date.AddDate(0, 0, days)
			if date.After(now) {
				break
			}
		}
	} else if ruleOfRepeat == "y" {
		date = start
		for {
			date = date.AddDate(1, 0, 0)
			if date.After(now) {
				break
			}
		}
	}

	return date.Format(DateFormat), nil
}
