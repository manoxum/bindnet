package hotspot

import (
	"testing"
	"time"
)

func TestContentScheduleActiveAt(t *testing.T) {
	// 22:00 -> 07:00, so em dias de semana (seg-sex).
	night := contentSchedule{Enabled: true, Days: []int{1, 2, 3, 4, 5}, StartMinute: 22 * 60, EndMinute: 7 * 60}
	at := func(day, hour int) time.Time { return time.Date(2026, 12, day, hour, 30, 0, 0, time.Local) } // 21/12/2026 = segunda
	cases := []struct {
		name string
		t    time.Time
		want bool
	}{
		{"segunda 23:30", at(21, 23), true},
		{"terca 06:30 (continua de segunda)", at(22, 6), true},
		{"terca 07:30", at(22, 7), false},
		{"sexta 23:30", at(25, 23), true},
		{"sabado 03:30 (continua de sexta)", at(26, 3), true},
		{"sabado 23:30", at(26, 23), false},
		{"domingo 03:30", at(27, 3), false},
	}
	for _, c := range cases {
		if got := night.activeAt(c.t); got != c.want {
			t.Errorf("%s: %v, quer %v", c.name, got, c.want)
		}
	}
	day := contentSchedule{Enabled: true, Days: []int{6, 7}, StartMinute: 9 * 60, EndMinute: 12 * 60}
	if !day.activeAt(at(26, 10)) || day.activeAt(at(26, 12)) || day.activeAt(at(21, 10)) {
		t.Error("janela diurna de fim de semana incorreta")
	}
	night.Enabled = false
	if night.activeAt(at(21, 23)) {
		t.Error("horario desligado nao pode estar ativo")
	}
}

func TestParseDaysIgnoresInvalid(t *testing.T) {
	if got := formatDays(parseDays("1, 8,0,x,7")); got != "1,7" {
		t.Fatalf("dias = %s", got)
	}
}
