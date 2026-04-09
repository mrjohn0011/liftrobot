import { useState } from 'react';
import { robotApi } from '../api/robot';
import type { RobotConfig } from '../api/types';

const EMPTY: RobotConfig = { ssid: '', pass: '', gh_token: '', gh_url: '', srv_domain: '' };

interface Props {
  onClose: () => void;
}

export function ConfigModal({ onClose }: Props) {
  const [cfg, setCfg] = useState<RobotConfig>(EMPTY);

  function handleChange(e: React.ChangeEvent<HTMLInputElement>) {
    setCfg(prev => ({ ...prev, [e.target.name]: e.target.value }));
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    robotApi.saveConfig(cfg);
    onClose();
  }

  return (
    <div className="fixed inset-0 bg-black/60 flex items-center justify-center z-50" onClick={onClose}>
      <div className="bg-gray-800 rounded-2xl p-6 w-full max-w-md shadow-2xl" onClick={e => e.stopPropagation()}>
        <h2 className="text-lg font-bold text-blue-400 mb-4">Настройки</h2>
        <form onSubmit={handleSubmit} className="flex flex-col gap-3">
          {[
            { name: 'ssid', label: 'WiFi SSID', type: 'text' },
            { name: 'pass', label: 'WiFi Password', type: 'text' },
            { name: 'gh_token', label: 'GitHub Token', type: 'text' },
            { name: 'gh_url', label: 'GitHub Release URL', type: 'text' },
            { name: 'srv_domain', label: 'Server Domain', type: 'text' },
          ].map(({ name, label, type }) => (
            <label key={name} className="flex flex-col gap-1 text-sm text-gray-300">
              {label}
              <input
                name={name}
                type={type}
                value={cfg[name as keyof RobotConfig]}
                onChange={handleChange}
                className="bg-gray-700 rounded-lg px-3 py-2 text-white outline-none focus:ring-2 focus:ring-blue-500"
                placeholder={label}
              />
            </label>
          ))}
          <p className="text-xs text-gray-500">Оставьте поля пустыми, чтобы не менять текущие значения. После сохранения робот перезагрузится.</p>
          <div className="flex gap-3 mt-2">
            <button type="button" onClick={onClose}
              className="flex-1 py-2 rounded-lg bg-gray-700 text-gray-300 hover:bg-gray-600">
              Отмена
            </button>
            <button type="submit"
              className="flex-1 py-2 rounded-lg bg-blue-600 text-white hover:bg-blue-500 font-medium">
              Сохранить
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
