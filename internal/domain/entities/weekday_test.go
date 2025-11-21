package entities_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
)

func TestWeekday_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input entities.Weekday
		want  string
	}{
		{entities.Monday, "Понедельник"},
		{entities.Tuesday, "Вторник"},
		{entities.Wednesday, "Среда"},
		{entities.Thursday, "Четверг"},
		{entities.Friday, "Пятница"},
		{entities.Saturday, "Суббота"},
		{entities.Sunday, "Воскресенье"},
		{entities.Weekday(-1), "%!Weekday(-1)"},
		{entities.Weekday(10), "%!Weekday(10)"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.input.String())
		})
	}
}

func TestWeekdayFromTimeWeekday(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input time.Weekday
		want  entities.Weekday
	}{
		{time.Monday, entities.Monday},
		{time.Tuesday, entities.Tuesday},
		{time.Wednesday, entities.Wednesday},
		{time.Thursday, entities.Thursday},
		{time.Friday, entities.Friday},
		{time.Saturday, entities.Saturday},
		{time.Sunday, entities.Sunday},
		{time.Weekday(10), entities.Weekday(-1)},
	}

	for _, tt := range tests {
		t.Run(tt.input.String(), func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, entities.WeekdayFromTimeWeekday(tt.input))
		})
	}
}
