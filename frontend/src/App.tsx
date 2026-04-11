import { useState } from 'react';
import Header from './components/Header';
import MovementControls from './components/movement/MovementControls';
import ServoControl from './components/ServoControl';
import CarriageControl from './components/CarriageControl';
import StatusPanel from './components/StatusPanel';
import { CameraFeed, type ArucoMarker } from './components/CameraFeed';
import MarkerStatus from './components/markers/MarkerStatus';
import { MovementParamsProvider } from './context/MovementParamsContext';
import { RobotStateProvider } from './context/RobotStateContext';
import { OverlayProvider } from './context/OverlayContext';

export function App() {
  const [markers, setMarkers] = useState<ArucoMarker[]>([]);

  return (
    <OverlayProvider>
      <MovementParamsProvider>
        <RobotStateProvider>
          <div className='flex flex-col gap-4 items-center'>
            <Header />
            <div className='flex flex-row gap-4'>
              <MarkerStatus markers={markers} />

              <div className='flex flex-col gap-4'>
                <div className='flex flex-row'>
                  <MovementControls />
                </div>
                <div className='flex flex-row gap-4'>
                  <ServoControl />
                  <CarriageControl />
                </div>
              </div>

              <div className='flex flex-col gap-4'>
                <CameraFeed onMarkers={setMarkers} />
                <StatusPanel />
              </div>
            </div>
          </div>
        </RobotStateProvider>
      </MovementParamsProvider>
    </OverlayProvider>
  );
}
