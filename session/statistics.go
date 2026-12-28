package session

import (
	"time"

	"github.com/google/uuid"
)

// BlankTime round-trips as -1 in the millisecond split file format.
const BlankTime = -time.Millisecond

func (s *SplitFile) AddRun(run *Run, rollingWindow int) {
	if run == nil {
		return
	}

	s.Runs = append(s.Runs, *run)

	if rollingWindow > 0 {
		s.RollingAverageRuns = rollingWindow
	}
}

// RebuildStatistics reads only this version's observations. Keep the original
// starting values so that an undo can restore the previous window and records.
func (s *SplitFile) RebuildStatistics() {
	if s == nil {
		return
	}
	window := s.RollingAverageRuns
	if window <= 0 {
		window = 20
	}
	leaves := getLeafSegments(s.Segments, nil)
	s.SOB, s.PB = 0, nil
	if len(leaves) == 0 {
		return
	}

	type observations struct {
		sum, gold time.Duration
		count     int
	}
	stats := make(map[uuid.UUID]*observations, len(leaves))
	for _, seg := range leaves {
		stats[seg.ID] = &observations{gold: BlankTime}
	}

	var fastest *Run
	for i := len(s.Runs) - 1; i >= 0; i-- {
		run := &s.Runs[i]
		if s.Version != 0 && run.SplitFileVersion != s.Version {
			continue
		}
		if run.Completed && (fastest == nil || run.TotalTime <= fastest.TotalTime) {
			fastest = run
		}
		for id, split := range run.Splits {
			obs := stats[id]
			if obs == nil || split.CurrentDuration < 0 {
				continue
			}
			if obs.gold < 0 || split.CurrentDuration < obs.gold {
				obs.gold = split.CurrentDuration
			}
			if obs.count < window {
				obs.sum += split.CurrentDuration
				obs.count++
			}
		}
	}

	var pbTarget time.Duration
	completeTarget := true
	for _, seg := range leaves {
		obs := stats[seg.ID]
		if seg.InitialTimes == nil {
			seg.InitialTimes = legacyStartingTimes(seg, obs.count > 0, fastest)
		}
		initial := seg.InitialTimes
		seg.Average = BlankTime
		// The starting average is one observation, older than every run.
		if initial.Average >= 0 && obs.count < window {
			obs.sum += initial.Average
			obs.count++
		}
		if obs.count > 0 {
			seg.Average = obs.sum / time.Duration(obs.count)
		}

		seg.Gold = initial.Gold
		if obs.gold >= 0 && (seg.Gold < 0 || obs.gold < seg.Gold) {
			seg.Gold = obs.gold
		}
		if seg.Gold >= 0 {
			s.SOB += seg.Gold
		}

		seg.PB = initial.PB
		if seg.PB < 0 {
			completeTarget = false
		} else {
			pbTarget += seg.PB
		}
	}

	// A PB is a single completed run, even if some of its splits are slower.
	if fastest != nil && (!completeTarget || fastest.TotalTime < pbTarget) {
		pb := deepCopyRun(*fastest)
		s.PB = &pb
		for _, seg := range leaves {
			if split, ok := pb.Splits[seg.ID]; ok {
				seg.PB = split.CurrentDuration
			}
		}
	}
	updateParentTimes(s.Segments)
}

// Older files store only the latest calculated values. Seed a comparison
// only if the history cannot reproduce it. Older empty files used zero.
func legacyStartingTimes(seg *Segment, observed bool, fastest *Run) *SegmentTimes {
	initial := &SegmentTimes{Average: BlankTime, PB: BlankTime, Gold: BlankTime}
	if !observed && seg.Average > 0 {
		initial.Average = seg.Average
	}
	if !observed && seg.Gold > 0 {
		initial.Gold = seg.Gold
	}
	if seg.PB > 0 {
		if fastest == nil {
			initial.PB = seg.PB
		} else if _, found := fastest.Splits[seg.ID]; !found {
			initial.PB = seg.PB
		}
	}
	return initial
}

func updateParentTimes(segments []Segment) {
	for i := range segments {
		parent := &segments[i]
		if len(parent.Children) == 0 {
			continue
		}
		updateParentTimes(parent.Children)
		parent.InitialTimes = nil
		parent.Average, parent.PB, parent.Gold = 0, 0, 0
		for _, child := range parent.Children {
			parent.Average = addChildTime(parent.Average, child.Average)
			parent.PB = addChildTime(parent.PB, child.PB)
			parent.Gold = addChildTime(parent.Gold, child.Gold)
		}
	}
}

func addChildTime(total, child time.Duration) time.Duration {
	if total < 0 || child < 0 {
		return BlankTime
	}
	// Use the same precision as the saved child fields and the editor.
	return total + child.Truncate(time.Millisecond)
}
