import { Dispatch, ReactElement, SetStateAction } from "react";

import { addTime } from "../../../hooks/splitFileEditor/useSegmentRows";
import SegmentPayload from "../../../models/segmentPayload";
import { RenderResult, RunningTotals } from "../types/render";
import { SegmentUpdater } from "../types/segment";
import { colorFromId } from "./hashColor";
import SegmentRow from "./SegmentRow";

type RenderSegmentRowsProps = {
    segments: SegmentPayload[];
    setSegments: Dispatch<SetStateAction<SegmentPayload[]>>;
    depth?: number;
    inheritedGroup?: string | null;

    totals?: RunningTotals;

    showCumulativeTimes: boolean;
    showMilliseconds: boolean;

    onDelete: (id: string) => void;
    onAddChild: (parent: SegmentPayload | null) => void;
    onUpdate: SegmentUpdater;
};

export function renderSegmentRows({
    segments,
    setSegments,
    depth = 0,
    inheritedGroup = null,
    totals = {
        avg: 0,
        pb: 0,
        gold: 0,
    },

    showCumulativeTimes,
    showMilliseconds,

    onDelete,
    onAddChild,
    onUpdate,
}: RenderSegmentRowsProps): RenderResult {
    let running = { ...totals };
    const rows: ReactElement[] = [];

    for (let i = 0; i < segments.length; i++) {
        const segment = segments[i];

        const children = segment.children ?? [];

        const hasChildren = children.length > 0;

        const childResult = hasChildren
            ? renderSegmentRows({
                  segments: children,
                  depth: depth + 1,
                  inheritedGroup: colorFromId(segment.id),
                  totals: running,

                  showCumulativeTimes,
                  showMilliseconds,

                  setSegments,

                  onDelete,
                  onAddChild,
                  onUpdate,
              })
            : null;

        rows.push(
            <SegmentRow
                key={segment.id}
                segment={segment}
                depth={depth}
                index={i}
                inheritedGroup={inheritedGroup}
                averageOffset={showCumulativeTimes ? running.avg : 0}
                pbOffset={showCumulativeTimes ? running.pb : 0}
                goldOffset={showCumulativeTimes ? running.gold : 0}
                showMilliseconds={showMilliseconds}
                setSegments={setSegments}
                onDelete={onDelete}
                onAddChild={onAddChild}
                onUpdate={onUpdate}
            />,
        );

        if (!hasChildren) {
            running = {
                avg: addTime(running.avg, segment.average),
                pb: addTime(running.pb, segment.pb),
                gold: addTime(running.gold, segment.gold),
            };
        }

        if (childResult) {
            rows.push(...childResult.rows);
            running = childResult.totals;
        }
    }

    return {
        rows,
        totals: running,
    };
}
