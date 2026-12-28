import { displayFormattedTimeParts, formatDuration, msToParts } from "../../../splitter/timer/timerUtils";

type SegmentTimeCellProps = {
    value: number;
    showMilliseconds: boolean;
};

export default function SegmentTimeCell({ value, showMilliseconds }: SegmentTimeCellProps) {
    if (value < 0) {
        return <td />;
    }

    return <td>{displayFormattedTimeParts(formatDuration(msToParts(value), false, showMilliseconds)).join("")}</td>;
}
