import { useState } from 'react';
import Header from './components/Header';
import MovementControls from './components/movement/MovementControls';
import ServoControl from './components/ServoControl';
import CarriageControl from './components/CarriageControl';
import StatusPanel from './components/StatusPanel';
import { CameraFeed, type ArucoMarker } from './components/CameraFeed';
import MarkerStatus from './components/markers/MarkerStatus';
import { MovementParamsProvider } from './context/MovementParamsContext';
import { RobotContextProvider } from './context/RobotStateContext';
import { OverlayProvider } from './context/OverlayContext';

export function App() {
  const [markers, setMarkers] = useState<ArucoMarker[]>([]);

  return (
    <OverlayProvider>
      <MovementParamsProvider>
        <RobotContextProvider>
          <div className='flex flex-col gap-4 p-4 flex-1 xl:max-w-[1280px] mx-auto'>
            <Header />
            <div className='flex xl:flex-row flex-col gap-4'>
              <MarkerStatus markers={markers} />

              <div className='flex flex-col gap-4 flex-1'>
                <div className='flex flex-row'>
                  <MovementControls />
                </div>
                <div className='flex flex-col xl:flex-row gap-4 flex-1'>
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
        </RobotContextProvider>
      </MovementParamsProvider>
    </OverlayProvider>
  );
}
