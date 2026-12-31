import { Events } from "@wailsio/runtime";
import { useEffect, useState } from "react";

export function useTimer(initial = 0) {
    const [time, setTime] = useState(initial);

    useEffect(() => {
        return Events.On("timer:update", ({ data: value }) => {
            setTime(value);
        });
    }, []);

    return time;
}
