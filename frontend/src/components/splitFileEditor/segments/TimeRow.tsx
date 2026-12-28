import { Fragment } from "react";

import { TimeFieldsProps, useTimeFields } from "../../../hooks/splitFileEditor/useTimeFields";

export function TimeRow(props: TimeFieldsProps) {
    const { fields, edit, finish } = useTimeFields(props);
    const placeholders = ["H", "MM", "SS", props.showMilliseconds ? "mmm" : "cc"];

    return (
        <div
            className="row segment-time"
            onBlur={(event) => {
                if (!event.currentTarget.contains(event.relatedTarget)) finish();
            }}
        >
            {fields.map((value, index) => (
                <Fragment key={index}>
                    {index > 0 && <span>{index === 3 ? "." : ":"}</span>}
                    <input
                        inputMode="numeric"
                        placeholder={placeholders[index]}
                        maxLength={index === 0 ? 6 : placeholders[index].length}
                        value={value}
                        onChange={(e) => edit(index, e.target.value)}
                    />
                </Fragment>
            ))}
        </div>
    );
}
