import MovementParams from './MovementParams';
import DirectionPad from './DirectionPad';
import Panel from '../common/Panel';
import Heading from '../common/Heading';
import StatusMessage from './StatusMessage';
import { MovementParamsProvider } from '../../context/MovementParamsContext';
import { robotApi } from '../../api/robot';
import { useRobotBusy } from '../../context/RobotStateContext';
import ActionButton, { ButtonSize } from '../common/ActionButton';
import FormInput from '../common/FormInput';
import React from 'react';

const ScriptControls: React.FC = () => {
  const busy = useRobotBusy();
  const [markerId, setMarkerId] = React.useState('1');

  return (
    <div className="flex flex-col gap-2">
      <Heading level={2}>Скрипты</Heading>
      <FormInput type='number' min={1} max={100} label="ID маркера" value={markerId} onChange={(e) => setMarkerId(e.target.value)} />
      <div className='flex sm:flex-col xl:flex-row gap-2'>
        <ActionButton
          label="Поиск"
          disabled={busy}
          size={ButtonSize.Full}
          keys={new Set(['1'])}
          isActive={false}
          onClick={() => robotApi.findMarker(parseInt(markerId, 10))}
        />
        <ActionButton
          label="Захват"
          disabled={busy}
          size={ButtonSize.Full}
          keys={new Set(['2'])}
          isActive={false}
          onClick={() => robotApi.findMarker(parseInt(markerId, 10))}
        />
        <ActionButton
          label="Доставка"
          disabled={busy}
          size={ButtonSize.Full}
          keys={new Set(['3'])}
          isActive={false}
          onClick={() => robotApi.findMarker(parseInt(markerId, 10))}
        />
      </div>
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
    <StatusMessage />
    <ScriptControls />
  </Panel>
);

MovementControls.displayName = 'MovementControls';
export default MovementControls;
