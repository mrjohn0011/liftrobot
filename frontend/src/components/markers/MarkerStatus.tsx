import { useState } from 'react';
import type { ArucoMarker } from '../CameraFeed';
import Heading from '../common/Heading';
import Marker from './Marker';
import Panel from '../common/Panel';
import { ChevronIcon } from '../../icons/ChevronIcon';

type Props = {
  markers: ArucoMarker[];
}

const MarkerStatus: React.FC<Props> = ({ markers }) => {
  const [collapsed, setCollapsed] = useState(false);

  return (
    <Panel className="flex-col gap-2 overflow-y-auto xl:min-w-60 xl:shrink-0">
      <Heading level={2}>
        <span className="mr-auto">Маркеры</span>
        <div className="flex flex-row gap-2 items-center xl:pointer-events-none" onClick={() => setCollapsed(c => !c)}>
          <span className="text-gray-400 text-sm">{markers.length}</span>
          <span className="w-5 h-5 xl:hidden">
            <ChevronIcon collapsed={collapsed} />
          </span>
        </div>
      </Heading>

      {!collapsed && markers.length === 0 && (<p className="text-gray-500 text-sm">Маркеры не обнаружены</p>)}
      {!collapsed && markers.length > 0 && markers.map(m => (<Marker key={m.id} marker={m} />))}
    </Panel>
  );
}

MarkerStatus.displayName = 'MarkerStatus';
export default MarkerStatus;
