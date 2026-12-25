package core

import (
	"fmt"
	"strings"
	"time"
)

type Day struct {
	Completed                              [4]int `json:"completed"`
	Work, Rest, Longest, Skipped, Deferred int
}
type Stats map[string]Day

func (d Day) Total() int { return d.Completed[0] + d.Completed[1] + d.Completed[2] + d.Completed[3] }
func (h Stats) Summary(now time.Time, days int) Day {
	var d Day
	for i := 0; i < days; i++ {
		v := h[now.AddDate(0, 0, -i).Format(time.DateOnly)]
		for j, n := range v.Completed {
			d.Completed[j] += n
		}
		d.Work += v.Work
		d.Rest += v.Rest
		d.Skipped += v.Skipped
		d.Deferred += v.Deferred
		d.Longest = max(d.Longest, v.Longest)
	}
	return d
}
func (h Stats) Record(now time.Time, k Kind, action string, seconds, streak int) {
	key := now.Format(time.DateOnly)
	d := h[key]
	switch action {
	case "work":
		d.Work += seconds
		d.Longest = max(d.Longest, streak)
	case "done":
		d.Completed[min(k, 3)]++
		// A click-through cue can finish while the user keeps typing.
		if k != Blink {
			d.Rest += seconds
		}
	case "skip":
		d.Skipped++
	case "later":
		d.Deferred++
	}
	h[key] = d
	cutoff := now.AddDate(0, 0, -366).Format(time.DateOnly)
	for key := range h {
		if key < cutoff {
			delete(h, key)
		}
	}
}
func Clock(d time.Duration) string {
	secs := max(0, int((d+time.Second-1)/time.Second))
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, (secs/60)%60, secs%60)
	}
	return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
}
func (s Settings) Prompts(k Kind) []string {
	if k > Walk {
		return []string{s.Extra[k-3].Name}
	}
	if s.Tone == 5 {
		return nil
	}
	if s.Tone == 4 {
		return s.Phrases[k]
	}
	tr := s.Tr
	texts := [3][4][]string{
		{
			{tr("Мягко поморгайте.", "Blink gently."), tr("Расслабьте глаза.", "Relax your eyes."), tr("Небольшая пауза для глаз.", "A little eye break.")},
			{tr("Время моргнуть.", "Blink now."), tr("Сделайте паузу и поморгайте.", "Pause and blink.")},
			{tr("Ваши глаза тоже в команде.", "Your eyes are on the team too."), tr("Моргните в ответ!", "Blink back!")},
			{tr("Поморгайте", "Blink")},
		}, {
			{tr("Найдите самый далёкий предмет за окном.", "Find the farthest object outside."), tr("Переведите взгляд вдаль и спокойно поморгайте.", "Look into the distance and blink gently."), tr("Посмотрите на дальнюю стену или на горизонт.", "Look at a distant wall or the horizon.")},
			{tr("Отведите взгляд от монитора.", "Look away from the screen."), tr("Посмотрите вдаль до конца перерыва.", "Look into the distance until the break ends.")},
			{tr("У окна сегодня отличное разрешение.", "The view outside has excellent resolution."), tr("Посмотрите вдаль. Курсор подождёт.", "Look far away. Your cursor can wait.")},
			{tr("Взгляд вдаль", "Look far away")},
		}, {
			{tr("Пройдитесь по этажу в удобном темпе.", "Take a short walk at a comfortable pace."), tr("Встаньте и дойдите до окна.", "Stand up and walk to a window."), tr("Самое время пройтись за водой.", "Take a walk and get some water.")},
			{tr("Встаньте и пройдитесь.", "Stand up and take a walk."), tr("Отойдите от стола. Пора пройтись.", "Step away from the desk for a walk.")},
			{tr("У кресла тоже перерыв. Пройдитесь!", "Your chair needs a break too. Take a walk!"), tr("Маршрут дня — до кухни и обратно.", "Today's route is to the kitchen and back.")},
			{tr("Короткая прогулка", "Take a short walk")},
		},
	}
	return append(texts[k][s.Tone], s.Phrases[k]...)
}
func (s Settings) Prompt(k Kind, b Bag) (string, Bag) {
	line, next := b.Pick(s.Prompts(k))
	if line != "" && strings.TrimSpace(s.Name) != "" {
		line = s.Name + ", " + line
	}
	return line, next
}

type MixState struct {
	Text   [3]Bag
	Sounds Bag
}
