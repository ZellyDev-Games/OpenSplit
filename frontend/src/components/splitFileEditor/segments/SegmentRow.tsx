/**
 * Renders a single segment row within the split editor.
 *
 * Supports nested segment groups, editing timing values,
 * grouping operations, icons, and child segment creation.
 */

import { CSSProperties, Dispatch, memo, SetStateAction } from "react";

import { groupIntoPreviousSibling, ungroupToTopLevel } from "../../../hooks/splitFileEditor/segmentGroup";
import { moveSegmentDown, moveSegmentUp } from "../../../hooks/splitFileEditor/segmentMove";
import SegmentPayload from "../../../models/segmentPayload";
import SegmentActionCell from "./cells/SegmentActionCell";
import SegmentChildActionsCell from "./cells/SegmentChildActionsCell";
import SegmentIconCell from "./cells/SegmentIconCell";
import SegmentNameCell from "./cells/SegmentNameCell";
import SegmentTimeCells from "./cells/SegmentTimeCells";
import { colorFromId } from "./hashColor";

type SegmentRowProps = {
    segment: SegmentPayload;

    depth: number;

    index: number;

    averageOffset: number;

    pbOffset: number;

    goldOffset: number;
    showMilliseconds: boolean;

    inheritedGroup: string | null;

    setSegments: Dispatch<SetStateAction<SegmentPayload[]>>;

    onDelete(id: string): void;

    onAddChild(segment: SegmentPayload): void;

    onUpdate(id: string, updater: (segment: SegmentPayload) => SegmentPayload): void;
};

function SegmentRow({
    segment,
    depth,
    index,
    averageOffset,
    pbOffset,
    goldOffset,
    showMilliseconds,
    inheritedGroup,
    setSegments,
    onDelete,
    onAddChild,
    onUpdate,
}: SegmentRowProps) {
    const hasChildren = (segment.children ?? []).length > 0;

    const rowGroup = hasChildren ? colorFromId(segment.id) : inheritedGroup;
    const rowStyle = rowGroup ? ({ "--group-bg": rowGroup } as CSSProperties) : undefined;
    const rowClassName = rowGroup ? (hasChildren ? "seg-group seg-group-parent" : "seg-group seg-group-child") : "";

    return (
        <tr className={rowClassName} style={rowStyle}>
            <SegmentActionCell
                segment={segment}
                index={index}
                depth={depth}
                onMoveUp={(id) => setSegments((prev) => moveSegmentUp(prev, id))}
                onMoveDown={(id) => setSegments((prev) => moveSegmentDown(prev, id))}
                onGroup={(id) => setSegments((prev) => groupIntoPreviousSibling(prev, id))}
                onUngroup={(id) => setSegments((prev) => ungroupToTopLevel(prev, id))}
            />

            <SegmentIconCell segment={segment} onUpdate={onUpdate} />

            <SegmentNameCell segment={segment} depth={depth} onUpdate={onUpdate} />

            <SegmentTimeCells
                segment={segment}
                averageOffset={averageOffset}
                pbOffset={pbOffset}
                goldOffset={goldOffset}
                showMilliseconds={showMilliseconds}
                onUpdate={onUpdate}
            />

            <SegmentChildActionsCell segment={segment} onAddChild={onAddChild} onDelete={onDelete} />
        </tr>
    );
}

export default memo(SegmentRow);
