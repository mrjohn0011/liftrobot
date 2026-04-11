import { robotApi } from '../../api/robot';
import { useRobotStateCtx, useRobotBusy } from '../../context/RobotStateContext';
import ActionButton, { ButtonColor, ButtonSize } from '../common/ActionButton';
import { RobotAction } from '../../api/types';
import { useMovementParams } from '../../context/MovementParamsContext';

const DirectionPad: React.FC = () => {
  const state = useRobotStateCtx();
  const busy = useRobotBusy();
  const action = state?.action;
  const params = useMovementParams();

  const p = {
    speed: params.speed,
    timeout: params.timeout,
    ...(params.minDistanceEnabled ? { minDistance: params.minDistance } : {})
  }

  return (<div className="flex flex-col items-center">
    <div className="flex flex-col items-center gap-2">
      <ActionButton disabled={busy} label="W" keys={new Set(['w', 'ц'])} onClick={() => robotApi.forward(p)} isActive={action === RobotAction.Forward} />

      <div className="flex flex-row gap-2">
        <ActionButton disabled={busy} label="A" keys={new Set(['a', 'ф'])} onClick={() => robotApi.left(p)} isActive={action === RobotAction.TurningLeft} />
        <ActionButton disabled={busy} label="S" keys={new Set(['s', 'ы'])} onClick={() => robotApi.backward(p)} isActive={action === RobotAction.Backward} />
        <ActionButton disabled={busy} label="D" keys={new Set(['d', 'в'])} onClick={() => robotApi.right(p)} isActive={action === RobotAction.TurningRight} />
      </div>

      <ActionButton
        label="СТОП"
        keys={new Set([' '])}
        onClick={robotApi.stop}
        disabled={!busy}
        color={ButtonColor.Red}
        size={ButtonSize.Full}
      />
    </div>
  </div>
  );
}

DirectionPad.displayName = 'DirectionPad';
export default DirectionPad;
