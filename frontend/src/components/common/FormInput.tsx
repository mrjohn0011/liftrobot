import React from 'react';

type Props = {
    label?: string;
    name?: string;
    value?: string;
    onChange?: (e: React.ChangeEvent<HTMLInputElement>) => void;
    placeholder?: string;
}

const FormInput: React.FC<Props> = ({ label, name, value, onChange, placeholder }) => (
    <label htmlFor={name} className="flex flex-col gap-1 text-sm text-gray-300">
        {label}
        <input
            id={name}
            name={name}
            type='text'
            value={value}
            onChange={onChange}
            className="bg-gray-700 rounded-lg px-3 py-2 text-white outline-none focus:ring-2 focus:ring-blue-500"
            placeholder={placeholder}
        />
    </label>
)

FormInput.displayName = 'FormInput';
export default FormInput;