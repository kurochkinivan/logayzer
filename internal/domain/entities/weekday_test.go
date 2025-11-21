package entities_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
)

func TestWeekday_StringRU(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input  entities.Weekday
		wantRU string
		wantEN string
	}{
		{entities.Monday, "Понедельник", "Monday"},
		{entities.Tuesday, "Вторник", "Tuesday"},
		{entities.Wednesday, "Среда", "Wednesday"},
		{entities.Thursday, "Четверг", "Thursday"},
		{entities.Friday, "Пятница", "Friday"},
		{entities.Saturday, "Суббота", "Saturday"},
		{entities.Sunday, "Воскресенье", "Sunday"},
		{entities.Weekday(-1), "%!Weekday(-1)", "%!Weekday(-1)"},
		{entities.Weekday(10), "%!Weekday(10)", "%!Weekday(10)"},
	}

	for _, tt := range tests {
		t.Run(tt.wantEN, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.wantEN, tt.input.String())
			assert.Equal(t, tt.wantRU, tt.input.StringRU())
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
