import { useCallback, useEffect, useState } from 'react';
import { robotApi } from '../api/robot';
import type { RobotConfig } from '../api/types';
import Panel from './common/Panel';
import Heading from './common/Heading';
import FormInput from './common/FormInput';
import ActionButton, { ButtonColor, ButtonSize } from './common/ActionButton';
import IconButton from './common/IconButton';
import { CloseIcon } from '../icons/CloseIcon';
import { ws } from '../api/ws';
import { useOverlay } from '../context/OverlayContext';

const EMPTY: RobotConfig = { ssid: '', pass: '', gh_token: '', gh_url: '', srv_domain: '' };
const FORM_FIELDS: { name: keyof RobotConfig; label: string }[] = [
  { name: 'ssid', label: 'WiFi SSID' },
  { name: 'pass', label: 'WiFi Password' },
  { name: 'gh_token', label: 'GitHub Token' },
  { name: 'gh_url', label: 'GitHub Release URL' },
  { name: 'srv_domain', label: 'Server Domain' }
];

const ConfigModal: React.FC = () => {
  const [cfg, setCfg] = useState<RobotConfig>(EMPTY);
  const { setOverlayVisible } = useOverlay();

  // Load stored settings from the robot when the modal opens
  useEffect(() => {
    const onMessage = (e: MessageEvent) => {
      if (typeof e.data !== 'string') return;
      try {
        const m = JSON.parse(e.data);
        if (m.type === 'config') {
          setCfg(prev => ({
            ssid: m.ssid || prev.ssid,
            pass: m.pass || prev.pass,
            gh_token: m.gh_token || prev.gh_token,
            gh_url: m.gh_url || prev.gh_url,
            srv_domain: m.srv_domain || prev.srv_domain
          }));
        }
      } catch { /* ignore non-JSON */ }
    };
    ws.addEventListener('message', onMessage);
    robotApi.getConfig();
    return () => ws.removeEventListener('message', onMessage);
  }, []);

  const handleChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    setCfg(prev => ({ ...prev, [e.target.name]: e.target.value }));
  }, []);

  const handleSubmit = useCallback((e: React.FormEvent) => {
    e.preventDefault();
    robotApi.saveConfig(cfg);
    setOverlayVisible(false);
  }, [cfg, setOverlayVisible]);

  return (
    <div className="fixed inset-0 bg-black/60 flex items-center justify-center z-50" onClick={() => setOverlayVisible(false)}>
      <Panel className="flex-col pb-6 flex-1 h-full xl:h-auto overflow-y-auto xl:max-w-md gap-4" onClick={e => e.stopPropagation()}>
        <div className="flex items-center justify-between">
          <Heading level={2}>Настройки</Heading>
          <IconButton icon={CloseIcon} onClick={() => setOverlayVisible(false)} title="Закрыть" className="w-5 h-5" />
        </div>
        <form onSubmit={handleSubmit} className="flex flex-col gap-3">
          {FORM_FIELDS.map(({ name, label }) => (
            <FormInput
              key={name}
              name={name}
              label={label}
              value={cfg[name]}
              onChange={handleChange}
              placeholder={label}
            />
          ))}
          <p className="text-xs text-gray-500">Сохранённые значения подгружаются с робота; пустые поля не затирают текущие. После сохранения робот перезагрузится.</p>
          <div className="flex gap-3 mt-2">
            <ActionButton label="Отмена" onClick={() => setOverlayVisible(false)} color={ButtonColor.Gray} size={ButtonSize.Full} />
            <ActionButton label="Сохранить" type="submit" color={ButtonColor.Blue} size={ButtonSize.Full} />
          </div>
        </form>
      </Panel>
    </div>
  );
}

ConfigModal.displayName = 'ConfigModal';
export default ConfigModal;
