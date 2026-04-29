import React from "react";
import { robotApi } from "../../api/robot";
import { useRobotBusy, useActiveScript } from "../../context/RobotStateContext";
import ActionButton, { ButtonSize } from "../common/ActionButton";
import FormInput from "../common/FormInput";
import Heading from "../common/Heading";

const ScriptControls: React.FC = () => {
    const busy = useRobotBusy();
    const activeScript = useActiveScript();
    const [markerId, setMarkerId] = React.useState('1');

    return (
        <div className="flex flex-col gap-2">
            <Heading level={2}>Скрипты</Heading>
            <FormInput type='number' min={1} max={100} label="ID маркера" value={markerId} onChange={(e) => setMarkerId(e.target.value)} disabled={busy} />
            <div className='flex sm:flex-col xl:flex-row gap-2'>
                <ActionButton
                    label="Поиск"
                    disabled={busy}
                    size={ButtonSize.Full}
                    isActive={activeScript === 'find_marker'}
                    onClick={() => robotApi.findMarker(parseInt(markerId, 10))}
                />
                <ActionButton
                    label="Захват"
                    disabled={busy}
                    size={ButtonSize.Full}
                    isActive={activeScript === 'grab'}
                    onClick={() => robotApi.findMarker(parseInt(markerId, 10))}
                />
                <ActionButton
                    label="Доставка"
                    disabled={busy}
                    size={ButtonSize.Full}
                    isActive={activeScript === 'deliver'}
                    onClick={() => robotApi.findMarker(parseInt(markerId, 10))}
                />
            </div>
        </div>
    );
};

ScriptControls.displayName = 'ScriptControls';
export default ScriptControls;