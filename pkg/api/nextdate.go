package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const DateExample = "20060102"

func after(date1, date2 time.Time) bool {
	// After возвращает true если момент времени date1 больше date2
	return date1.Format(DateExample) > date2.Format(DateExample)
}

func daysRule(now, date time.Time, interval int) (time.Time, error) {
	if interval > 400 || interval <= 0 {
		return time.Time{}, errors.New("интервал должен быть от 1 до 400")
	}
	for {
		date = date.AddDate(0, 0, interval)
		if after(date, now) {
			break
		}
	}
	return date, nil
}

func yearRule(now, date time.Time) time.Time {
	for {
		date = date.AddDate(1, 0, 0)
		if after(date, now) {
			break
		}
	}
	return date
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	if repeat == "" {
		return "", errors.New("в параметре пустая строка")
	}

	date, err := time.Parse(DateExample, dstart)
	if err != nil {
		return "", errors.New("время в переменной dstart не может быть преобразовано в корректную дату")
	}
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	result := strings.Split(repeat, " ")

	if result[0] == "d" && len(result) == 2 {
		interval, err := strconv.Atoi(result[1])
		if err != nil {
			return "", errors.New("строка не может быть преобразована в целое число")
		}

		date, err = daysRule(now, date, interval)
		if err != nil {
			return "", errors.New("ошибка вычисления следующей даты ")
		}
		return date.Format(DateExample), nil

	} else if result[0] == "y" && len(result) == 1 {
		date = yearRule(now, date)
		return date.Format(DateExample), nil
	} else {
		return "", errors.New("указан неверный формат repeat")
	}
}
