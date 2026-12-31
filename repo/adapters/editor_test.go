package adapters

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zellydev-games/opensplit/dto"
	"github.com/zellydev-games/opensplit/session"
)

func roundTrip(t *testing.T, sf session.SplitFile) session.SplitFile {
	t.Helper()
	data, err := SplitFileToFrontEnd(DomainSplitFileToDTO(sf))
	if err != nil {
		t.Fatal(err)
	}
	payload, err := JSONSplitFileToDTO(string(data))
	if err != nil {
		t.Fatal(err)
	}
	got, err := DTOSplitFileToDomain(payload)
	if err != nil {
		t.Fatal(err)
	}
	got.InitializeStatistics(sf.RollingAverageRuns)
	return got
}

func observation(version int, id uuid.UUID, seconds int) session.Run {
	duration := time.Duration(seconds) * time.Second
	return session.Run{
		ID: uuid.New(), Completed: true, SplitFileVersion: version, TotalTime: duration,
		Splits: map[uuid.UUID]session.Split{
			id: {SplitSegmentID: id, CurrentDuration: duration, CurrentCumulative: duration},
		},
	}
}

func TestEditorVersionHistoryAndRollingAverage(t *testing.T) {
	id := uuid.New()
	previous := session.SplitFile{
		ID: uuid.New(), Version: 4, Segments: []session.Segment{{ID: id}},
		Runs: []session.Run{observation(4, id, 2), observation(4, id, 4)},
	}
	previous.Runs[0].LeafSegments = []session.Segment{{ID: id, Name: "Prior name"}}
	previous.InitializeStatistics(3)
	history := DomainSplitFileToDTO(previous).Runs
	edited := session.SplitFile{ID: previous.ID, Segments: []session.Segment{{ID: id, Average: 12 * time.Second, PB: 10 * time.Second, Gold: 6 * time.Second}}}
	edited.PrepareEditorSave(&previous)
	edited = roundTrip(t, edited)
	if edited.Version != 5 || len(edited.Runs[0].LeafSegments) != 1 || !reflect.DeepEqual(DomainSplitFileToDTO(edited).Runs, history) {
		t.Fatalf("edited version or prior history lost: %+v", edited)
	}
	for i, test := range []struct{ run, avg, pb, gold int }{
		{18, 15, 10, 6}, // slower run, initial average counts once
		{9, 13, 9, 6},   // faster PB, still slower than gold
		{3, 10, 3, 3},   // three real observations displace the initial average
		{6, 6, 3, 3},
	} {
		run := observation(5, id, test.run)
		edited.AddRun(&run, 3)
		edited.RebuildStatistics()
		edited = roundTrip(t, edited)
		got := edited.Segments[0]
		if got.Average != time.Duration(test.avg)*time.Second || got.PB != time.Duration(test.pb)*time.Second || got.Gold != time.Duration(test.gold)*time.Second || edited.SOB != got.Gold {
			t.Fatalf("after run %d: %+v", i+1, got)
		}
		if i == 0 && edited.PB != nil {
			t.Fatal("slower run replaced manual PB")
		}
	}
	edited.Runs = edited.Runs[:3]
	edited.RebuildStatistics()
	if got := edited.Segments[0]; got.Average != 15*time.Second || got.PB != 10*time.Second || got.Gold != 6*time.Second {
		t.Fatalf("undo failed to restore comparisons: %+v", got)
	}
}

func TestEditorBlankAndParentTimes(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	blank := session.BlankTime
	sf := session.SplitFile{ID: uuid.New(), Segments: []session.Segment{
		{ID: uuid.New(), Children: []session.Segment{
			{ID: a, Average: blank, PB: blank, Gold: blank},
			{ID: uuid.New(), Children: []session.Segment{{ID: b, Average: 2 * time.Second, PB: time.Second, Gold: time.Second}}},
		}},
	}}
	sf.PrepareEditorSave(nil)
	sf = roundTrip(t, sf)
	if got := sf.Segments[0]; got.Average != blank || got.PB != blank || got.Gold != blank {
		t.Fatalf("incomplete parent should be blank: %+v", got)
	}
	edit := session.DeepCopySplitFile(&sf)
	first := &edit.Segments[0].Children[0]
	first.Average, first.PB, first.Gold = 5*time.Second, 4*time.Second, 3*time.Second
	edit.PrepareEditorSave(&sf)
	parent := DomainSplitFileToDTO(edit).Segments[0]
	if edit.Version != 1 || parent.Average != 7000 || parent.PB != 5000 || parent.Gold != 4000 || parent.Children[1].Average != 2000 {
		t.Fatalf("incorrect saved parent: %+v", parent)
	}

	cleared := session.DeepCopySplitFile(&edit)
	cleared.Segments[0].Children[0].Average = blank
	cleared.PrepareEditorSave(&edit)
	cleared = roundTrip(t, cleared)
	got := cleared.Segments[0].Children[0]
	if cleared.Version != 2 || got.Average != blank || got.PB != 4*time.Second || got.Gold != 3*time.Second {
		t.Fatalf("clearing average changed another field: %+v", got)
	}
	run := observation(2, a, 7)
	run.Completed = false
	cleared.AddRun(&run, 3)
	cleared.RebuildStatistics()
	if parent := cleared.Segments[0]; parent.Average != 9*time.Second || parent.PB != 5*time.Second || parent.Gold != 4*time.Second {
		t.Fatalf("partial run should start a fresh average: %+v", parent)
	}
	clean, err := CleanSplitFile(DomainSplitFileToDTO(cleared))
	if err != nil {
		t.Fatal(err)
	}
	if child := clean.Segments[0].Children[0]; child.Average != -1 || child.PB != -1 || child.Gold != -1 || child.InitialTimes != nil {
		t.Fatalf("export leaked comparison data: %+v", child)
	}
}

func TestMetadataSavePreservesVersionAndObservations(t *testing.T) {
	id := uuid.New()
	previous := session.SplitFile{ID: uuid.New(), Version: 2, Segments: []session.Segment{{ID: id}}, Runs: []session.Run{observation(2, id, 1), observation(2, id, 2), observation(2, id, 2)}}
	previous.InitializeStatistics(3)
	payload := DomainSplitFileToDTO(previous)
	payload.Segments[0].Name = "Renamed"
	payload.Segments[0].InitialTimes = nil
	payload.Segments = append(payload.Segments, dto.Segment{ID: uuid.NewString(), Average: -1, PB: -1, Gold: -1})
	payload.Runs = nil
	edited, err := DTOSplitFileToDomain(payload)
	if err != nil {
		t.Fatal(err)
	}
	edited.PrepareEditorSave(&previous)
	if edited.Version != 2 || len(edited.Runs) != 3 || edited.Segments[0].Average != previous.Segments[0].Average || edited.Segments[1].Average != session.BlankTime {
		t.Fatalf("metadata save reset statistics: %+v", edited)
	}
	edited.Segments[0].Gold = session.BlankTime
	edited.PrepareEditorSave(&previous)
	edited = roundTrip(t, edited)
	if edited.Version != 3 || edited.Segments[0].Gold != session.BlankTime || edited.Segments[0].Average.Milliseconds() != 1666 || edited.Segments[0].PB != time.Second {
		t.Fatalf("cleared gold or untouched values lost: %+v", edited)
	}
}

func TestDeletingPBStartsFreshWithoutRelabelingRuns(t *testing.T) {
	id := uuid.New()
	original := session.SplitFile{
		ID:       uuid.New(),
		Segments: []session.Segment{{ID: id}},
		Runs:     []session.Run{observation(0, id, 5)},
	}
	original.InitializeStatistics(2)

	edited := session.DeepCopySplitFile(&original)
	edited.Segments[0].PB = session.BlankTime
	edited.PrepareEditorSave(&original)
	edited = roundTrip(t, edited)
	if edited.Version != 1 || edited.PB != nil || edited.Segments[0].PB != session.BlankTime {
		t.Fatalf("deleted PB restored from old history: %+v", edited)
	}

	run := observation(1, id, 9)
	edited.AddRun(&run, 2)
	edited.RebuildStatistics()
	got := edited.Segments[0]
	if got.PB != 9*time.Second || got.Gold != 5*time.Second || got.Average != 7*time.Second {
		t.Fatalf("first new run after deletion: %+v", got)
	}

	next := session.DeepCopySplitFile(&edited)
	next.Segments[0].PB = 12 * time.Second
	next.PrepareEditorSave(&edited)
	next = roundTrip(t, next)
	if next.Version != 2 || next.Segments[0].PB != 12*time.Second || next.Segments[0].Average != 7*time.Second {
		t.Fatalf("manual replacement did not survive reload: %+v", next)
	}
	if len(next.Runs) != 2 || next.Runs[0].SplitFileVersion != 0 || next.Runs[1].SplitFileVersion != 1 {
		t.Fatalf("historical run versions changed: %+v", next.Runs)
	}
}
