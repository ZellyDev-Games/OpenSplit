import { useState } from "react";

import { msToParts } from "../../components/splitter/timer/timerUtils";

export type TimeFieldsProps = {
    time: number;
    offset: number;
    showMilliseconds: boolean;
    onChange: (duration: number) => void;
};

function parts(time: number, milliseconds: boolean) {
    if (time < 0) return ["", "", "", ""];
    const p = msToParts(time);
    return [
        String(p.hours),
        String(p.minutes),
        String(p.seconds),
        milliseconds ? String(p.milliseconds).padStart(3, "0") : String(p.centis).padStart(2, "0"),
    ];
}

export function useTimeFields({ time, offset, showMilliseconds, onChange }: TimeFieldsProps) {
    // Keep partially typed fields intact while moving between parts of a time.
    const [draft, setDraft] = useState<string[] | null>(null);
    const fields = draft ?? parts(time, showMilliseconds);

    function edit(index: number, value: string) {
        if (!/^\d*$/.test(value)) return;
        const next = fields.slice();
        next[index] = value;
        const [h, m, s, f] = next;
        const base = Number(h) * 3600000 + Number(m) * 60000 + Number(s) * 1000;
        const fraction = Number(f.padEnd(3, "0"));
        const total = base + fraction;
        if (!Number.isSafeInteger(total)) return;

        if (value === "" && total === 0) {
            setDraft(null);
            onChange(-1);
            return;
        }

        setDraft(next);
        // Keep the hidden millisecond digit when changing only H, M or S.
        const remainder = !showMilliseconds && index !== 3 && time >= 0 ? time % 10 : 0;
        const duration = total + remainder - offset;
        if (duration >= 0) onChange(duration);
    }

    return { fields, edit, finish: () => setDraft(null) };
}
