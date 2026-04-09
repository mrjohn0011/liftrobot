// WebSocket singleton connecting to the broker server
const wsProtocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
export const ws = new WebSocket(`${wsProtocol}//${location.host}/ui`);

export function wsSend(cmd: object): void {
  if (ws.readyState === WebSocket.OPEN) {
    console.debug('WS send', cmd);
    ws.send(JSON.stringify(cmd));
  }
}
