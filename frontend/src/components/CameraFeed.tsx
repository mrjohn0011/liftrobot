import { useEffect, useRef, useState } from 'react';
import Panel from './common/Panel';
import Heading from './common/Heading';
import StatusButton from './common/StatusButton';
import IconButton from './common/IconButton';
import { SettingsIcon } from '../icons/SettingsIcon';
import type { CameraTelemetry } from '../api/types';
import cn from 'classnames';

export interface ArucoMarker {
  id: number;
  distance_mm: number;
  offset_x_mm: number;
  yaw_deg: number;
  corners: [number, number][];
}

function mergeMarkers(
  incoming: ArucoMarker[],
  seenAt: Map<number, number>,
  current: ArucoMarker[]
): ArucoMarker[] {
  const now = Date.now();
  const byId = new Map(incoming.map(m => [m.id, m]));
  incoming.forEach(m => seenAt.set(m.id, now));
  for (const [id, ts] of seenAt) {
    if (now - ts > 500) seenAt.delete(id);
  }
  return [...seenAt.keys()]
    .map(id => byId.get(id) ?? current.find(m => m.id === id)!)
    .filter(Boolean);
}

function drawMarkerOverlay(ctx: CanvasRenderingContext2D, markers: ArucoMarker[]) {
  for (const m of markers) {
    const c = m.corners;

    // Bounding box
    ctx.beginPath();
    ctx.moveTo(c[0][0], c[0][1]);
    for (let i = 1; i < 4; i++) ctx.lineTo(c[i][0], c[i][1]);
    ctx.closePath();
    ctx.strokeStyle = '#00ff88';
    ctx.lineWidth = 2;
    ctx.stroke();

    // ID label above the marker
    const cx = (c[0][0] + c[1][0] + c[2][0] + c[3][0]) / 4;
    const top = Math.min(...c.map(p => p[1]));
    ctx.font = 'bold 12px monospace';
    ctx.textAlign = 'center';
    ctx.fillStyle = 'rgba(0,0,0,0.6)';
    const label = `ID:${m.id}`;
    const w = ctx.measureText(label).width + 8;
    ctx.fillRect(cx - w / 2, top - 18, w, 16);
    ctx.fillStyle = '#00ff88';
    ctx.fillText(label, cx, top - 5);
  }
}

interface Props {
  onMarkers?: (markers: ArucoMarker[]) => void;
}

const defaultTelemetry: CameraTelemetry = {
  camera_online: false,
  camera_ip: null,
  camera_fps: 0,
  client_fps: 0,
  client_dropped_frames: 0,
};

export function CameraFeed({ onMarkers }: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [telemetry, setTelemetry] = useState<CameraTelemetry>(defaultTelemetry);
  const markersRef = useRef<ArucoMarker[]>([]);
  const markerSeenAtRef = useRef<Map<number, number>>(new Map());

  useEffect(() => {
    let ws: WebSocket;
    let stopped = false;

    function connect() {
      const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws';
      ws = new WebSocket(`${protocol}://${window.location.host}/cam/stream`);
      ws.binaryType = 'blob';

      ws.onclose = () => {
        setTelemetry(defaultTelemetry);
        if (!stopped) setTimeout(connect, 2000);
      };

      ws.onmessage = async (e: MessageEvent<Blob | string>) => {
        if (typeof e.data === 'string') {
          const msg = JSON.parse(e.data);
          if (msg.type === 'telemetry') {
            setTelemetry({
              camera_online: msg.camera_online ?? false,
              camera_ip: msg.camera_ip ?? null,
              camera_fps: msg.camera_fps ?? 0,
              client_fps: msg.client_fps ?? 0,
              client_dropped_frames: msg.client_dropped_frames ?? 0,
            });
          } else if (msg.type === 'aruco_data') {
            markersRef.current = mergeMarkers(
              msg.markers ?? [],
              markerSeenAtRef.current,
              markersRef.current
            );
            onMarkers?.(markersRef.current);
          }
          return;
        }

        const canvas = canvasRef.current;
        if (!canvas) return;
        const bitmap = await createImageBitmap(e.data);
        canvas.width = bitmap.width;
        canvas.height = bitmap.height;
        const ctx = canvas.getContext('2d')!;
        ctx.drawImage(bitmap, 0, 0);
        bitmap.close();
        drawMarkerOverlay(ctx, markersRef.current);
      };
    }

    connect();
    return () => {
      stopped = true;
      if (ws.readyState === WebSocket.CONNECTING) {
        ws.onopen = () => ws.close();
      } else if (ws.readyState === WebSocket.OPEN) {
        ws.close();
      }
    };
  }, []);

  return (
    <Panel className="flex-col gap-4 pb-6">
      <Heading level={2}>
        <div className="flex flex-1 flex-col gap-2">
          <div className="flex flex-row">
            Камера
            <div className="flex gap-2 items-center ml-auto">
              <StatusButton size='small' isOnline={telemetry.camera_online} />
              <IconButton
                onClick={() => window.open(`http://${telemetry.camera_ip}`, '_blank')}
                title="Настройки камеры"
                icon={SettingsIcon}
                className="w-4 h-4"
                disabled={!telemetry.camera_online || !telemetry.camera_ip}
              />
            </div>
          </div>
          <div className="flex gap-4 text-xs font-mono text-gray-400 font-thin">
            <span>FPS: {telemetry.client_fps}</span>
            <span>FPS камеры: {telemetry.camera_fps}</span>
            <span>Потери: {telemetry.client_dropped_frames}</span>
          </div>
        </div>

      </Heading>

      <Panel bgClassName="bg-black" className="self-center overflow-hidden w-full xl:w-[320px] relative">
        <canvas
          ref={canvasRef}
          className={cn({
            'block': telemetry.camera_online,
            'hidden': !telemetry.camera_online,
          }, "w-full h-auto max-w-[320px] mx-auto aspect-32/24")}
        />
        {!telemetry.camera_online && (
          <div className="flex h-[240px] flex-1">
            <span className="text-gray-500 m-auto">Камера не подключена</span>
          </div>
        )}
      </Panel>
    </Panel>
  );
}
