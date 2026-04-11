import { useRobotOnline } from '../context/RobotStateContext';
import { useOverlay } from '../context/OverlayContext';
import { ConfigModal } from './ConfigModal';
import Panel from './common/Panel';
import StatusButton from './common/StatusButton';
import IconButton from './common/IconButton';
import { SettingsIcon } from '../icons/SettingsIcon';
import Heading from './common/Heading';

const Header: React.FC = () => {
  const connected = useRobotOnline();
  const { overlayVisible: showConfig, setOverlayVisible: setShowConfig } = useOverlay();

  return (
    <>
      <Panel className="flex-row flex-1">
        <Heading level={1}>Робот-погрузчик</Heading>
        <div className="flex flex-row ml-auto gap-4 items-center">
          <StatusButton isOnline={connected} />
          <IconButton
            className="w-6 h-6"
            disabled={!connected}
            icon={SettingsIcon}
            onClick={() => setShowConfig(true)}
            title="Настройки"
          />
        </div>
      </Panel>
      {showConfig && <ConfigModal onClose={() => setShowConfig(false)} />}
    </>
  );
}

Header.displayName = 'Header';
export default Header;
