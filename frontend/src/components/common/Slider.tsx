import React from 'react';

type Props = {
    prefix?: string;
    postfixFormat?: (value: number) => string;
    onSwitch?: (enabled: boolean) => void;
    disabled?: boolean;
    min?: number;
    max?: number;
    step?: number;
    value: number;
    onChange: (v: number) => void;
}

const Slider: React.FC<Props> = ({ prefix, postfixFormat, onSwitch, disabled, min, max, step, value, onChange }) => (
    <div className="flex flex-row gap-2">
        {prefix && <label className="text-gray-300 text-sm w-20 shrink-0">{prefix}</label>}
        <input
            disabled={disabled}
            type="range"
            min={min}
            max={max}
            step={step}
            value={value}
            onChange={e => onChange(Number(e.target.value))}
            className="flex-1 accent-blue-500 disabled:opacity-30"
        />
        {onSwitch && <label className="relative cursor-pointer">
            <input
                type="checkbox"
                className="sr-only peer"
                onChange={e => onSwitch && onSwitch(e.target.checked)}
            />
            <div className="w-11 h-6 bg-gray-600 rounded-full peer peer-checked:after:translate-x-full peer-checked:bg-blue-600 after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:rounded-full after:h-5 after:w-5 after:transition-all" />
        </label>}
        {postfixFormat && <span className="text-white font-mono text-sm w-20 text-right">{postfixFormat(value)}</span>}
    </div>
)

Slider.displayName = 'Slider';
export default Slider;