package session

import (
	"time"

	"github.com/google/uuid"
)

// PrepareEditorSave starts a new statistical history only for timing changes.
// The loaded session owns run history and the version, never the editor payload.
func (s *SplitFile) PrepareEditorSave(previous *SplitFile) {
	leaves := getLeafSegments(s.Segments, nil)
	old := make(map[uuid.UUID]*Segment)
	if previous != nil {
		s.Version = previous.Version
		s.Runs = previous.Runs
		s.RollingAverageRuns = previous.RollingAverageRuns
		s.WR = previous.WR
		s.ShowCompletedAttempts = previous.ShowCompletedAttempts
		for _, seg := range getLeafSegments(previous.Segments, nil) {
			old[seg.ID] = seg
		}
	} else {
		s.Version = 0
		s.Runs = nil
	}

	changed := false
	for _, seg := range leaves {
		before := old[seg.ID]
		if before == nil {
			changed = changed || seg.Average >= 0 || seg.Gold >= 0 || seg.PB >= 0
		} else if seg.editorTimes() != before.editorTimes() {
			changed = true
		}
	}
	if previous != nil && changed {
		s.Version++
	}

	for _, seg := range leaves {
		if before := old[seg.ID]; before != nil && !changed {
			seg.InitialTimes = before.InitialTimes
		} else {
			// Carry every displayed time forward, including explicit blanks.
			initial := seg.editorTimes()
			seg.InitialTimes = &initial
		}
	}
	s.RebuildStatistics()
}

// Averages may contain fractions of a millisecond that the editor never saw.
func (seg *Segment) editorTimes() SegmentTimes {
	return SegmentTimes{
		Average: seg.Average.Truncate(time.Millisecond),
		PB:      seg.PB.Truncate(time.Millisecond),
		Gold:    seg.Gold.Truncate(time.Millisecond),
	}
}
