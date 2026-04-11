import React from 'react';

type Props = {
    icon: React.ComponentType;
    disabled?: boolean;
    onClick: () => void;
    title?: string;
    className?: string;
}

const IconButton: React.FC<Props> = ({ icon: Icon, onClick, title, disabled, className }) => (
    <button
        onClick={onClick}
        title={title}
        className={`text-gray-400 hover:text-white transition-colors disabled:text-gray-600 disabled:hover:text-gray-600 ${className}`}
        disabled={disabled}
    >
        <Icon />
    </button>
)

IconButton.displayName = 'IconButton';
export default IconButton;