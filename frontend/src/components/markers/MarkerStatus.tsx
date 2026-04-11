import { useState } from 'react';
import type { ArucoMarker } from '../CameraFeed';
import Heading from '../common/Heading';
import Marker from './Marker';
import Panel from '../common/Panel';
import IconButton from '../common/IconButton';
import { ChevronIcon } from '../../icons/ChevronIcon';

type Props = {
  markers: ArucoMarker[];
}

const MarkerStatus: React.FC<Props> = ({ markers }) => {
  const [collapsed, setCollapsed] = useState(false);

  return (
    <Panel className="flex-col gap-2 overflow-y-auto min-w-60 shrink-0">
      <Heading level={2}>
        Маркеры {markers.length > 0 && <span className="text-gray-400 font-normal">({markers.length})</span>}
        <IconButton icon={() => <ChevronIcon collapsed={collapsed} />} onClick={() => setCollapsed(c => !c)} title={collapsed ? 'Развернуть' : 'Свернуть'} className="w-5 h-5 ml-auto xl:invisible" />
      </Heading>

      {!collapsed && markers.length === 0 && (<p className="text-gray-500 text-sm">Маркеры не обнаружены</p>)}
      {!collapsed && markers.length > 0 && markers.map(m => (<Marker key={m.id} marker={m} />))}
    </Panel>
  );
}

MarkerStatus.displayName = 'MarkerStatus';
export default MarkerStatus;
