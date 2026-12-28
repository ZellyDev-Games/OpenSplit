import { useCallback, useMemo, useState } from "react";

import SegmentPayload from "../../models/segmentPayload";
import { cloneSegments } from "./segmentClone";
import { updateSegmentRecursive } from "./segmentUpdate";
import { withParentTimes } from "./useSegmentRows";

export function useSegmentEditor(initialSegments: SegmentPayload[]) {
    const [segments, setSegments] = useState<SegmentPayload[]>(() => cloneSegments(initialSegments));

    const [showCumulativeTimes, setShowCumulativeTimes] = useState(false);

    const addSegment = useCallback((parent: SegmentPayload | null) => {
        const child = new SegmentPayload();
        setSegments((prev) =>
            parent
                ? updateSegmentRecursive(prev, parent.id, (segment) => ({
                      ...segment,
                      children: [...segment.children, child],
                  }))
                : [...prev, child],
        );
    }, []);

    const updateSegment = useCallback((id: string, updater: (segment: SegmentPayload) => SegmentPayload) => {
        setSegments((prev) => updateSegmentRecursive(prev, id, updater));
    }, []);

    const deleteSegment = useCallback((id: string) => {
        setSegments((prev) => updateSegmentRecursive(prev, id, () => null));
    }, []);

    return {
        segments: useMemo(() => withParentTimes(segments), [segments]),
        setSegments,

        showCumulativeTimes,
        setShowCumulativeTimes,

        addSegment,
        updateSegment,
        deleteSegment,
    };
}
