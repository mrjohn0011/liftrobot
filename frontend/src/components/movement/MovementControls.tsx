import MovementParams from './MovementParams';
import DirectionPad from './DirectionPad';
import Panel from '../common/Panel';
import Heading from '../common/Heading';
import StatusMessage from './StatusMessage';
import { MovementParamsProvider } from '../../context/MovementParamsContext';
import { robotApi } from '../../api/robot';
import { useRobotBusy } from '../../context/RobotStateContext';
import ActionButton, { ButtonColor, ButtonSize } from '../common/ActionButton';

const ScriptControls: React.FC = () => {
  const busy = useRobotBusy();
  return (
    <div className="flex flex-col gap-2">
      <Heading level={2}>Скрипты</Heading>
      <ActionButton
        label="Найти маркер 1"
        disabled={busy}
        color={ButtonColor.Blue}
        size={ButtonSize.Full}
        onClick={() => robotApi.findMarker(1)}
      />
    </div>
  );
};

const MovementControls: React.FC = () => (
  <Panel className="flex flex-col gap-6 flex-1">
    <Heading level={2}>Управление движением</Heading>
    <MovementParamsProvider>
      <MovementParams />
      <DirectionPad />
    </MovementParamsProvider>
    <ScriptControls />
    <StatusMessage />
  </Panel>
);

MovementControls.displayName = 'MovementControls';
export default MovementControls;
