import { useRobotState } from '../hooks/useRobotState';
import { robotApi } from '../api/robot';
import Panel from './common/Panel';
import Heading from './common/Heading';
import { RefreshIcon } from '../icons/RefreshIcon';
import IconButton from './common/IconButton';
import { useWsConnection } from '../hooks/useWsConnection';

const StatusPanel: React.FC = () => {
  const state = useRobotState();
  const isConnected = useWsConnection();

  return (
    <Panel className="flex-col gap-4 pb-6 flex-1">
      <Heading level={2}>
        Статус (JSON)
        <IconButton
          onClick={robotApi.getState}
          title="Обновить статус"
          icon={RefreshIcon}
          className="w-4 h-4 ml-auto"
          disabled={!isConnected}
        />
      </Heading>
      <Panel bgClassName="bg-black" className="flex-col text-green-500 text-xs overflow-auto whitespace-pre-wrap flex-1">
        {state ? JSON.stringify(state, null, 2) : 'Ожидание данных...'}
      </Panel>
    </Panel>
  );
}

StatusPanel.displayName = 'StatusPanel';
export default StatusPanel;

