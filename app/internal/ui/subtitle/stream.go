package subtitle

import (
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	revealFade    = 175 * time.Millisecond
	revealLead    = 8 * time.Millisecond
	rewriteFade   = 120 * time.Millisecond
	rewriteLead   = 20 * time.Millisecond
	promoFade     = 110 * time.Millisecond
	blurClearFrac = .60
	blurMix       = .90
	sharpFloor    = .15
	baseSpeed     = 55.0
	catchUpSec    = .085
	rateSmooth    = 12.0
	idleReset     = 150 * time.Millisecond
	previewRatio  = .55 / .80
	alphaSteps    = 32
	minInkAlpha   = float32(1) / 255
)

type streamRun struct {
	text      string
	alpha     float32
	blurAlpha float32
}

type textStream struct {
	init       bool
	wasEarlier bool
	runes      []rune
	born       []time.Time
	dur        []time.Duration
	preview    []bool
	promo      []time.Time
	shown      int
	pacing     bool
	rate       float64
	carry      float64
	lastStep   time.Time
}

func (s *textStream) settle(cur []rune, stableCount int, pending bool) {
	n := len(cur)
	s.runes = cur
	s.born = make([]time.Time, n)
	s.dur = make([]time.Duration, n)
	s.preview = make([]bool, n)
	s.promo = make([]time.Time, n)
	for i := range n {
		s.preview[i] = pending && i >= stableCount
	}
	s.shown = n
	s.pacing = false
	s.carry = 0
}

func (s *textStream) clear() {
	s.runes, s.born, s.dur, s.preview, s.promo = nil, nil, nil, nil, nil
	s.shown, s.pacing, s.carry = 0, false, 0
}

func (s *textStream) updatePreview(stableCount int, pending bool, now time.Time) {
	for i := range s.runes {
		next := pending && i >= stableCount
		s.promo[i] = nextPromo(s.preview[i], next, s.promo[i], now)
		s.preview[i] = next
	}
}

func (s *textStream) sync(text string, stableCount int, pending, earlier bool, now time.Time, animate bool) {
	if s.wasEarlier && !earlier {
		s.clear()
	}
	s.wasEarlier = earlier
	cur := []rune(text)
	if !s.init || !animate {
		s.init = true
		s.settle(cur, stableCount, pending)
		return
	}
	if len(cur) == 0 {
		s.clear()
		return
	}
	if slices.Equal(s.runes, cur) {
		s.updatePreview(stableCount, pending, now)
		s.advance(now)
		return
	}
	n := len(cur)
	born := make([]time.Time, n)
	dur := make([]time.Duration, n)
	prev := make([]bool, n)
	promo := make([]time.Time, n)
	for i := range n {
		prev[i] = pending && i >= stableCount
	}
	shown := 0
	if shift, matched := scrollShift(s.runes, cur); matched > 0 {
		for j := range matched {
			src, dst := shift+j, 1+j
			born[dst] = s.born[src]
			dur[dst] = s.dur[src]
			promo[dst] = nextPromo(s.preview[src], prev[dst], s.promo[src], now)
		}
		shiftedShown := max(0, s.shown-shift)
		shown = min(n, 1+shiftedShown)
		remain := max(0, min(len(s.runes), s.shown)-(shift+matched))
		replacedEnd := min(shown, 1+matched+remain)
		rewriteAt := now.Add(-rewriteLead)
		for i := 1 + matched; i < replacedEnd; i++ {
			born[i], dur[i] = rewriteAt, rewriteFade
		}
	} else if len(s.runes) > 0 && s.runes[0] == '…' && cur[0] != '…' {
		rewriteAt := now.Add(-rewriteLead)
		for i := range n {
			born[i], dur[i] = rewriteAt, rewriteFade
		}
		shown = n
	} else {
		common := 0
		for common < len(s.runes) && common < n && s.runes[common] == cur[common] {
			born[common] = s.born[common]
			dur[common] = s.dur[common]
			promo[common] = nextPromo(s.preview[common], prev[common], s.promo[common], now)
			common++
		}
		shown = min(n, s.shown)
		rewriteAt := now.Add(-rewriteLead)
		for i := common; i < shown; i++ {
			born[i], dur[i] = rewriteAt, rewriteFade
		}
	}
	s.runes, s.born, s.dur, s.preview, s.promo, s.shown = cur, born, dur, prev, promo, shown
	s.advance(now)
}

func (s *textStream) advance(now time.Time) {
	n := len(s.runes)
	if s.shown >= n {
		s.pacing, s.carry = false, 0
		if !s.lastStep.IsZero() && now.Sub(s.lastStep) > idleReset {
			s.rate = baseSpeed
		}
		return
	}
	if !s.pacing {
		if s.rate < baseSpeed || (!s.lastStep.IsZero() && now.Sub(s.lastStep) > idleReset) {
			s.rate = baseSpeed
		}
		end := nextUnit(s.runes, s.shown)
		bornAt := now.Add(-revealLead)
		for i := s.shown; i < end; i++ {
			s.born[i], s.dur[i] = bornAt, revealFade
		}
		s.shown = end
		s.pacing = s.shown < n
		s.carry = 0
		s.lastStep = now
		return
	}
	dt := now.Sub(s.lastStep)
	if dt <= 0 {
		return
	}
	s.lastStep = now
	dtSec := min(dt.Seconds(), .05)
	backlog := float64(n - s.shown)
	target := max(baseSpeed, backlog/catchUpSec)
	s.rate += (target - s.rate) * min(1, dtSec*rateSmooth)
	s.carry += s.rate * dtSec
	units := int(s.carry)
	if units <= 0 {
		return
	}
	s.carry -= float64(units)
	var released [][2]int
	for range units {
		if s.shown >= n {
			break
		}
		prev := s.shown
		s.shown = nextUnit(s.runes, prev)
		released = append(released, [2]int{prev, s.shown})
	}
	span := min(dt, 50*time.Millisecond)
	count := len(released)
	for idx, seg := range released {
		offset := time.Duration(0)
		if count > 1 {
			offset = span * time.Duration(count-1-idx) / time.Duration(count)
		}
		bornAt := now.Add(-offset)
		for i := seg[0]; i < seg[1]; i++ {
			s.born[i], s.dur[i] = bornAt, revealFade
		}
	}
	if s.shown >= n {
		s.pacing, s.carry = false, 0
	}
}

func (s *textStream) runs(now time.Time) (runs []streamRun, animating, varied, blurred bool) {
	if len(s.runes) == 0 {
		return nil, false, false, false
	}
	var cur strings.Builder
	have := false
	var lastKey int
	var lastA, lastB float32
	flush := func() {
		if cur.Len() > 0 {
			runs = append(runs, streamRun{text: cur.String(), alpha: lastA, blurAlpha: lastB})
			cur.Reset()
		}
	}
	for i, r := range s.runes {
		rev := float32(1)
		softness := float32(0)
		if i >= s.shown {
			rev = 0
			animating = true
		} else if !s.born[i].IsZero() && s.dur[i] > 0 {
			elapsed := now.Sub(s.born[i])
			switch {
			case elapsed <= 0:
				rev = 0
				animating = true
			case elapsed >= s.dur[i]:
				s.born[i], s.dur[i] = time.Time{}, 0
			default:
				p := float32(elapsed) / float32(s.dur[i])
				rev = easeOutCubic(p)
				if p < blurClearFrac {
					softness = 1 - easeOutCubic(p/blurClearFrac)
				}
				animating = true
			}
		}
		base := float32(1)
		switch {
		case s.preview[i]:
			base = previewRatio
		case !s.promo[i].IsZero():
			elapsed := now.Sub(s.promo[i])
			if elapsed >= promoFade {
				s.promo[i] = time.Time{}
			} else {
				t := easeOutCubic(max(0, float32(elapsed)/float32(promoFade)))
				base = previewRatio + (1-previewRatio)*t
				animating = true
			}
		}
		a := rev * base
		sharpA := a
		blurA := float32(0)
		if a > 0 && softness > 0 {
			sharpA = max(minInkAlpha, a*(sharpFloor+(1-sharpFloor)*(1-softness)))
			blurA = a * softness * blurMix
		}
		qA, outA := quantizeAlpha(sharpA, base == previewRatio && rev == 1 && softness == 0)
		qB, outB := quantizeAlpha(blurA, false)
		if outB > 0 {
			blurred = true
			varied = true
		}
		if outA < 1 {
			varied = true
		}
		key := (qA+2)*64 + (qB + 2)
		if have && key != lastKey {
			flush()
		}
		if !have || key != lastKey {
			have, lastKey, lastA, lastB = true, key, outA, outB
		}
		cur.WriteRune(r)
	}
	flush()
	return runs, animating, varied, blurred
}

func quantizeAlpha(a float32, exactPreview bool) (int, float32) {
	switch {
	case a <= 0:
		return 0, 0
	case a >= 1:
		return alphaSteps, 1
	case exactPreview:
		return -1, previewRatio
	default:
		q := max(1, int(a*alphaSteps+.5))
		if q >= alphaSteps {
			return alphaSteps, 1
		}
		return q, float32(q) / alphaSteps
	}
}

func nextUnit(runes []rune, i int) int {
	n := len(runes)
	for i < n && unicode.IsSpace(runes[i]) {
		i++
	}
	if i < n {
		i++
	}
	for i < n && isAttachedPunct(runes[i]) {
		i++
	}
	return i
}

func isAttachedPunct(r rune) bool {
	return strings.ContainsRune("。．，,、！？!?:;：；”’」』】）》)].…—", r)
}

func nextPromo(was, is bool, prev time.Time, now time.Time) time.Time {
	switch {
	case is:
		return time.Time{}
	case was:
		return now
	default:
		return prev
	}
}

func scrollShift(prev, cur []rune) (shift, matched int) {
	if len(cur) < 2 || cur[0] != '…' || len(prev) == 0 {
		return 0, 0
	}
	start := 0
	baseK := 0
	if prev[0] == '…' {
		for 1+baseK < len(prev) && 1+baseK < len(cur) && prev[1+baseK] == cur[1+baseK] {
			baseK++
		}
		if 1+baseK == len(prev) {
			return 0, 0
		}
		start = 2
	}
	bestS, bestK := 0, baseK
	for s := start; s < len(prev); s++ {
		k := 0
		for s+k < len(prev) && 1+k < len(cur) && prev[s+k] == cur[1+k] {
			k++
		}
		if k > bestK {
			bestS, bestK = s, k
		}
	}
	if bestK == baseK || (bestK < 2 && !(bestK == 1 && bestS+bestK == len(prev))) {
		return 0, 0
	}
	return bestS, bestK
}

func easeOutCubic(t float32) float32 {
	t = min(max(t, 0), 1)
	u := 1 - t
	return 1 - u*u*u
}
