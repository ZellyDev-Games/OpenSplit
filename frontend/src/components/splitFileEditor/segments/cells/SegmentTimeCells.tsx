import SegmentPayload from "../../../../models/segmentPayload";
import { SegmentUpdater } from "../../types/segment";
import { TimeRow } from "../TimeRow";
import SegmentTimeCell from "./SegmentTimeCell";

type Props = {
    segment: SegmentPayload;
    averageOffset: number;
    pbOffset: number;
    goldOffset: number;
    showMilliseconds: boolean;
    onUpdate: SegmentUpdater;
};

export default function SegmentTimeCells({
    segment,
    averageOffset,
    pbOffset,
    goldOffset,
    showMilliseconds,
    onUpdate,
}: Props) {
    function cell(field: "average" | "pb" | "gold", offset: number) {
        const value = segment[field];
        const time = value < 0 ? -1 : value + offset;
        if (segment.children.length) {
            return <SegmentTimeCell value={time} showMilliseconds={showMilliseconds} />;
        }

        return (
            <td>
                <TimeRow
                    time={time}
                    offset={offset}
                    showMilliseconds={showMilliseconds}
                    onChange={(duration) => onUpdate(segment.id, (s) => ({ ...s, [field]: duration }))}
                />
            </td>
        );
    }

    return (
        <>
            {cell("average", averageOffset)}
            {cell("pb", pbOffset)}
            {cell("gold", goldOffset)}
        </>
    );
}
