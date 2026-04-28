import React from 'react';

type Props = {
    label?: string;
    type?: 'text' | 'number';
    min?: number;
    max?: number;
    name?: string;
    value?: string;
    onChange?: (e: React.ChangeEvent<HTMLInputElement>) => void;
    placeholder?: string;
}

const FormInput: React.FC<Props> = ({ label, name, type = 'text', min, max, value, onChange, placeholder }) => (
    <label htmlFor={name} className="flex flex-col gap-1 text-sm text-gray-300">
        {label}
        <input
            id={name}
            name={name}
            type={type}
            min={min}
            max={max}
            value={value}
            onChange={onChange}
            className="bg-gray-700 rounded-lg px-3 py-2 text-white outline-none focus:ring-2 focus:ring-blue-500"
            placeholder={placeholder}
        />
    </label>
)

FormInput.displayName = 'FormInput';
export default FormInput;