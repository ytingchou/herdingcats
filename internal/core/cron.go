package core

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embed tz database: corporate Windows may lack zoneinfo
)

// Cron is a parsed 5-field cron expression: minute hour day-of-month month day-of-week.
// Supports *, */n, a-b, a-b/n, comma lists. Day-of-week 0 and 7 = Sunday.
type Cron struct {
	Expr                          string
	minute, hour, dom, month, dow map[int]bool
	domRestricted, dowRestricted  bool
}

func parseCronField(s string, lo, hi int) (map[int]bool, error) {
	out := map[int]bool{}
	for _, part := range strings.Split(s, ",") {
		step := 1
		base := part
		if i := strings.Index(part, "/"); i >= 0 {
			base = part[:i]
			n, err := strconv.Atoi(part[i+1:])
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("bad step in %q", part)
			}
			step = n
		}
		var a, b int
		if base == "*" {
			a, b = lo, hi
		} else if i := strings.Index(base, "-"); i > 0 {
			var err error
			if a, err = strconv.Atoi(base[:i]); err != nil {
				return nil, fmt.Errorf("bad range %q", part)
			}
			if b, err = strconv.Atoi(base[i+1:]); err != nil {
				return nil, fmt.Errorf("bad range %q", part)
			}
		} else {
			n, err := strconv.Atoi(base)
			if err != nil {
				return nil, fmt.Errorf("bad value %q", part)
			}
			a, b = n, n
			if step != 1 {
				b = hi // "2/5" means from 2 to max step 5 (Vixie cron)
			}
		}
		if a < lo || b > hi || a > b {
			return nil, fmt.Errorf("value out of range %d-%d in %q", lo, hi, part)
		}
		for v := a; v <= b; v += step {
			out[v] = true
		}
	}
	return out, nil
}

func ParseCron(expr string) (*Cron, error) {
	f := strings.Fields(expr)
	if len(f) != 5 {
		return nil, fmt.Errorf("cron expression needs 5 fields (minute hour day month weekday), got %d: %q", len(f), expr)
	}
	c := &Cron{Expr: expr, domRestricted: f[2] != "*", dowRestricted: f[4] != "*"}
	var err error
	if c.minute, err = parseCronField(f[0], 0, 59); err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	if c.hour, err = parseCronField(f[1], 0, 23); err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	if c.dom, err = parseCronField(f[2], 1, 31); err != nil {
		return nil, fmt.Errorf("day-of-month: %w", err)
	}
	if c.month, err = parseCronField(f[3], 1, 12); err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	if c.dow, err = parseCronField(f[4], 0, 7); err != nil {
		return nil, fmt.Errorf("day-of-week: %w", err)
	}
	if c.dow[7] {
		c.dow[0] = true
		delete(c.dow, 7)
	}
	return c, nil
}

func (c *Cron) matches(t time.Time) bool {
	if !c.minute[t.Minute()] || !c.hour[t.Hour()] || !c.month[int(t.Month())] {
		return false
	}
	domOK := c.dom[t.Day()]
	dowOK := c.dow[int(t.Weekday())]
	// Standard cron: when both dom and dow are restricted, either may match.
	if c.domRestricted && c.dowRestricted {
		return domOK || dowOK
	}
	return domOK && dowOK
}

// Next returns the first matching time strictly after `from`, in loc.
func (c *Cron) Next(from time.Time, loc *time.Location) time.Time {
	t := from.In(loc).Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(2, 0, 0)
	for t.Before(limit) {
		if c.matches(t) {
			return t
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}
}

func LoadTZ(name string) (*time.Location, error) {
	if name == "" {
		name = "Asia/Taipei"
	}
	return time.LoadLocation(name)
}
