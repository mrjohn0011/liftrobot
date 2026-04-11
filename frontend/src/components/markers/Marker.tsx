import React from 'react';
import type { ArucoMarker } from '../CameraFeed';
import Panel from '../common/Panel';

type Props = {
    marker: ArucoMarker;
}

const Marker: React.FC<Props> = ({ marker }) => {
    const offsetSign = marker.offset_x_mm > 0 ? '+' : '';
    const yawSign = marker.yaw_deg > 0 ? '+' : '';
    const centered = Math.abs(marker.offset_x_mm) < 10;

    return (
        <Panel className="flex-col text-sm font-mono" bgClassName="bg-gray-700">
            <div className="flex flex-row gap-8">
                <span className="text-gray-400">ID</span>
                <span className="text-white font-bold ml-auto">{marker.id}</span>
            </div>

            <div className="flex flex-row gap-8">
                <span className="text-gray-400">L</span>
                <span className="text-white ml-auto">{marker.distance_mm.toFixed(0)} мм</span>
            </div>

            <div className="flex flex-row gap-8">
                <span className="text-gray-400">dX</span>
                <span className={centered ? 'text-green-400 ml-auto' : 'text-yellow-400 ml-auto'}>
                    {offsetSign}{marker.offset_x_mm.toFixed(0)} мм
                </span>
            </div>

            <div className="flex flex-row gap-8">
                <span className="text-gray-400">Угол</span>
                <span className="text-white ml-auto">{yawSign}{marker.yaw_deg.toFixed(1)}°</span>
            </div>
        </Panel>
    );
}

Marker.displayName = 'Marker';
export default Marker;