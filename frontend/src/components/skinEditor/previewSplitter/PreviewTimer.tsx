import { Events } from "@wailsio/runtime";
import { useEffect } from "react";

interface Props {
    value: number;
}

export default function PreviewTimer({ value }: Props) {
    useEffect(() => {
        const frame = requestAnimationFrame(() => {
            Events.Emit("timer:update", value);
        });

        return () => {
            cancelAnimationFrame(frame);
        };
    }, [value]);

    return null;
}
