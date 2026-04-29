import MovementParams from './MovementParams';
import DirectionPad from './DirectionPad';
import Panel from '../common/Panel';
import Heading from '../common/Heading';
import StatusMessage from './StatusMessage';
import { MovementParamsProvider } from '../../context/MovementParamsContext';
import React from 'react';
import ScriptControls from './ScriptControls';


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
