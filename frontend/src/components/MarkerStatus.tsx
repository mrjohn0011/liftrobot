import type { ArucoMarker } from './CameraFeed';

interface Props {
  markers: ArucoMarker[];
}

export function MarkerStatus({ markers }: Props) {
  return (
    <div className="bg-gray-800 p-4 rounded-2xl shadow-lg">
      <h2 className="text-lg font-semibold text-white mb-3">Маркеры</h2>
      {markers.length === 0 ? (
        <p className="text-gray-500 text-sm">Маркеры не обнаружены</p>
      ) : (
        <div className="flex flex-col gap-2">
          {markers.map(m => {
            const offsetSign = m.offset_x_mm > 0 ? '+' : '';
            const yawSign = m.yaw_deg > 0 ? '+' : '';
            const centered = Math.abs(m.offset_x_mm) < 10;
            return (
              <div key={m.id} className="bg-gray-700 rounded-xl p-3 grid grid-cols-2 gap-x-4 gap-y-1 text-sm font-mono">
                <span className="text-gray-400">ID</span>
                <span className="text-white font-bold">{m.id}</span>

                <span className="text-gray-400">Расстояние</span>
                <span className="text-white">{m.distance_mm.toFixed(0)} мм</span>

                <span className="text-gray-400">Смещение X</span>
                <span className={centered ? 'text-green-400' : 'text-yellow-400'}>
                  {offsetSign}{m.offset_x_mm.toFixed(0)} мм
                </span>

                <span className="text-gray-400">Угол</span>
                <span className="text-white">{yawSign}{m.yaw_deg.toFixed(1)}°</span>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
