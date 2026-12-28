import { CSSProperties } from "react";

import SegmentPayload from "../../../../models/segmentPayload";

type SegmentNameCellProps = {
    segment: SegmentPayload;

    depth: number;

    onUpdate(id: string, updater: (segment: SegmentPayload) => SegmentPayload): void;
};

export default function SegmentNameCell({ segment, depth, onUpdate }: SegmentNameCellProps) {
    return (
        <td
            className="segment-name-cell"
            style={
                {
                    "--segment-depth": depth,
                } as CSSProperties
            }
        >
            <div className="segment-name" data-name={segment.name}>
                <textarea
                    aria-label="Segment name"
                    rows={1}
                    wrap="soft"
                    value={segment.name}
                    onKeyDown={(event) => {
                        if (event.key === "Enter") event.preventDefault();
                    }}
                    onChange={(event) => {
                        const name = event.target.value.replace(/[\r\n]+/g, " ");
                        onUpdate(segment.id, (current) => ({ ...current, name }));
                    }}
                />
            </div>
        </td>
    );
}
