import type { ArucoMarker } from '../CameraFeed';
import Heading from '../common/Heading';
import Marker from './Marker';
import Panel from '../common/Panel';

type Props = {
  markers: ArucoMarker[];
}

const MarkerStatus: React.FC<Props> = ({ markers }) => (
  <Panel className="flex-col gap-2 overflow-y-auto min-w-60 shrink-0">
    <Heading level={2}>Маркеры</Heading>
    {markers.length === 0 ? (
      <p className="text-gray-500 text-sm">Маркеры не обнаружены</p>
    ) : markers.map(m => (<Marker key={m.id} marker={m} />))}
  </Panel>
)

MarkerStatus.displayName = 'MarkerStatus';
export default MarkerStatus;
