package core

import "time"

// A schedule covers one user session. Extra timers do not reset the built-ins.
type Schedule struct {
	Due                       [MaxTimers]time.Time
	PausedAt, ResumeAt        time.Time
	last                      time.Time
	idleReset, muted, snoozed [MaxTimers]bool
}

func (p *Schedule) Reset(now time.Time, s Settings) {
	*p = Schedule{last: now}
	for k := Kind(0); k < s.N(); k++ {
		p.Restart(k, now, s)
	}
}

// Return starts fresh intervals after an absence, unless the user chose a
// later deadline. A still-active pause keeps its original reference time.
func (p *Schedule) Return(now time.Time, s Settings) {
	if p.Paused() {
		if p.ResumeAt.IsZero() || now.Before(p.ResumeAt) {
			return
		}
		p.Resume(p.ResumeAt)
	}
	p.last = now
	for k := Kind(0); k < s.N(); k++ {
		// Some monotonic clocks stop in sleep. Compare deferred wall times.
		if p.snoozed[k] {
			p.Due[k] = p.Due[k].Round(0)
		}
		p.restartUnlessSnoozed(k, now, s)
	}
}

func (p *Schedule) restartUnlessSnoozed(k Kind, now time.Time, s Settings) {
	if p.snoozed[k] && p.Due[k].After(now) && s.Enabled(k, now) {
		p.idleReset[k] = false
		return
	}
	p.Restart(k, now, s)
}

func (p *Schedule) Restart(k Kind, now time.Time, s Settings) {
	p.Due[k] = now.Add(s.At(k).Interval())
	p.muted[k] = !s.Enabled(k, now)
	p.idleReset[k] = false
	p.snoozed[k] = false
}
func (p *Schedule) Complete(k Kind, now time.Time, s Settings) {
	p.Restart(k, now, s)
	if k <= Walk {
		for i := Blink; i < k; i++ {
			p.restartUnlessSnoozed(i, now, s)
		}
	}
}

// Blink is measured start-to-start. Never replay a backlog on a slow machine.
func (p *Schedule) BlinkDone(start, now time.Time, s Settings) {
	p.Restart(Blink, now, s)
	if next := start.Add(s.At(Blink).Interval()); next.After(now) {
		p.Due[Blink] = next
	}
}
func (p *Schedule) Snooze(k Kind, now time.Time, s Settings) {
	until := now.Add(time.Duration(s.Snooze) * time.Minute)
	start := Blink
	if k > Walk {
		start = k
	}
	for i := start; i <= k; i++ {
		if i == k || p.Due[i].Before(until) {
			p.Due[i] = until
			p.snoozed[i] = true
		}
	}
}
func (p *Schedule) Paused() bool { return !p.PausedAt.IsZero() }
func (p *Schedule) Pause(now time.Time, d time.Duration) {
	if !p.Paused() {
		p.PausedAt = now
	}
	if d == 0 {
		p.ResumeAt = time.Time{}
	} else {
		// Wall-clock deadline, including time spent in system sleep.
		p.ResumeAt = now.Add(d).Round(0)
	}
}
func (p *Schedule) Resume(now time.Time) {
	if !p.Paused() {
		return
	}
	for i := range p.Due {
		if !p.Due[i].IsZero() {
			p.Due[i] = now.Add(p.Due[i].Sub(p.PausedAt))
		}
	}
	p.PausedAt = time.Time{}
	p.ResumeAt = time.Time{}
	p.last = now
}
func (p *Schedule) Next(now time.Time) (Kind, bool) {
	k, _, ok := p.Advance(now, Defaults(), 0, Allow)
	return k, ok
}

// Advance accounts for idle/DND time before evaluating priority. A held
// notification is still due on return. Freeze preserves remaining time.
func (p *Schedule) Advance(now time.Time, s Settings, idle time.Duration, policy int) (Kind, bool, bool) {
	if p.Paused() {
		if p.ResumeAt.IsZero() || now.Before(p.ResumeAt) {
			return 0, false, false
		}
		p.Resume(p.ResumeAt)
	}
	dt := max(time.Duration(0), now.Sub(p.last))
	p.last = now
	var ready [MaxTimers]bool
	for k := Kind(0); k < s.N(); k++ {
		if !s.Enabled(k, now) {
			p.muted[k] = true
			continue
		}
		if p.muted[k] || p.Due[k].IsZero() {
			p.Restart(k, now, s)
		}
		active := s.At(k).Counting
		if s.ReadMode {
			active = 0
		}
		if active == 2 && idle >= time.Duration(s.ResetIdle)*time.Minute {
			p.idleReset[k] = true
		}
		if policy == Freeze || active != 0 && idle >= time.Duration(s.Idle)*time.Minute {
			p.Due[k] = p.Due[k].Add(dt)
			continue
		}
		if p.idleReset[k] {
			p.restartUnlessSnoozed(k, now, s)
		}
		ready[k] = true
	}
	if policy == Hold || policy == Freeze {
		return 0, false, false
	}
	// Avoid postponing a higher-priority break because of a lower one.
	order := []Kind{Walk, Far}
	for k := Kind(3); k < s.N(); k++ {
		order = append(order, k)
	}
	order = append(order, Blink)
	for pass := 0; pass < 2; pass++ {
		for _, k := range order {
			if !ready[k] {
				continue
			}
			left := p.Due[k].Sub(now)
			if pass == 0 && left > 0 {
				continue
			}
			warning := s.Warning
			if k == Blink {
				warning = s.NoticeBlink
			}
			if pass == 1 && (p.snoozed[k] || left <= 0 || left > min(time.Duration(warning)*time.Second, s.At(k).Interval()/2)) {
				continue
			}
			merge := false
			for j := k + 1; j <= Walk; j++ {
				horizon := time.Duration(s.Merge) * time.Second
				if k == Blink {
					horizon = s.At(k).Duration()
				}
				if ready[j] && p.Due[j].Sub(p.Due[k]) <= horizon {
					merge = true
					break
				}
			}
			if !merge {
				return k, pass == 1, true
			}
		}
	}
	return 0, false, false
}
