import React from 'react';
import { RobotAction } from '../../api/types';
import { useRobotStateCtx } from '../../context/RobotStateContext';
import cn from 'classnames';

const ACTION_LABELS: Record<RobotAction, string> = {
    [RobotAction.Idle]: 'ожидает команду',
    [RobotAction.Forward]: 'едет вперед',
    [RobotAction.Backward]: 'едет назад',
    [RobotAction.TurningRight]: 'поворачивает направо',
    [RobotAction.TurningLeft]: 'поворачивает налево',
    [RobotAction.CarriageUp]: 'поднимает каретку',
    [RobotAction.CarriageDown]: 'опускает каретку',
    [RobotAction.CarriageBackoff]: 'достиг концевика и отводит каретку',
    [RobotAction.Servo]: 'двигает сервопривод',
};

const StatusMessage: React.FC = () => {
    const state = useRobotStateCtx();
    const action = state?.action || RobotAction.Idle;
    const active = action && action !== RobotAction.Idle;

    return (
        <div className={cn({
            'opacity-0': !active,
            'opacity-100': active,
        }, "text-sm text-center transition-opacity duration-200 text-yellow-400")}>
            {`Робот ${ACTION_LABELS[action] ?? action}`}
        </div >
    )
}

StatusMessage.displayName = 'StatusMessage';
export default StatusMessage;