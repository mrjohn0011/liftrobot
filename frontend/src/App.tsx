import { useState } from 'react';
import { Header } from './components/Header';
import { MovementControls } from './components/MovementControls';
import { ServoControl } from './components/ServoControl';
import { CarriageControl } from './components/CarriageControl';
import { StatusPanel } from './components/StatusPanel';
import { CameraFeed, type ArucoMarker } from './components/CameraFeed';
import { MarkerStatus } from './components/MarkerStatus';
import { MovementParamsProvider } from './context/MovementParamsContext';
import { RobotStateProvider } from './context/RobotStateContext';
import { OverlayProvider } from './context/OverlayContext';

export function App() {
  const [markers, setMarkers] = useState<ArucoMarker[]>([]);

  return (
    <OverlayProvider>
    <MovementParamsProvider>
      <RobotStateProvider>
        <div className="min-h-screen bg-gray-900 text-white p-4 md:p-8">
          <div className="max-w-6xl mx-auto">
            <Header />
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
              <div className="lg:col-span-2 flex flex-col gap-6 order-2 lg:order-1">
                <MovementControls />
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
                  <ServoControl />
                  <CarriageControl />
                </div>
              </div>
              <div className="lg:col-span-1 flex flex-col gap-6 order-1 lg:order-2">
                <CameraFeed onMarkers={setMarkers} />
                <StatusPanel />
                <MarkerStatus markers={markers} />
              </div>
            </div>
          </div>
        </div>
      </RobotStateProvider>
    </MovementParamsProvider>
    </OverlayProvider>
  );
}
