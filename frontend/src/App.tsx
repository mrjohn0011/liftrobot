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
          <div className="min-h-screen min-w-[300px] md:min-w-[1280px] bg-gray-900 text-white p-4 md:p-6">
            <div className="max-w-7xl mx-auto">
              <Header />

              {/*
                Mobile  : single column, order controlled by `order-N`
                Desktop : three columns via lg:grid-cols-[14rem_1fr_auto]
              */}
              <div className="mt-6 grid grid-cols-1 lg:grid-cols-[14rem_1fr_auto] gap-6 lg:items-start">

                {/* ── Col 1: Markers (last on mobile) ── */}
                <div className="order-5 lg:order-1 lg:overflow-y-auto h-full">
                  <MarkerStatus markers={markers} />
                </div>

                {/* ── Col 2: Movement + servo/carriage (second on mobile) ── */}
                <div className="order-2 h-full lg:order-2 flex flex-col gap-4">
                  <MovementControls />
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <ServoControl />
                    <CarriageControl />
                  </div>
                </div>

                {/* ── Col 3: Camera (320×240) + status (first on mobile) ── */}
                <div className="order-1 lg:order-3 flex flex-col gap-4 items-center lg:items-stretch">
                  <CameraFeed onMarkers={setMarkers} />
                  <div className="w-full" style={{ maxWidth: 352 }}>
                    <StatusPanel />
                  </div>
                </div>

              </div>
            </div>
          </div>
        </RobotStateProvider>
      </MovementParamsProvider>
    </OverlayProvider>
  );
}
