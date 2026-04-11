import React from 'react';
import cn from 'classnames';

type Props = {
    isOnline: boolean;
    size?: 'small' | 'medium';
    className?: string;
}

const StatusButton: React.FC<Props> = ({ isOnline, size = 'medium', className }) => (
    <div className={cn("flex items-center gap-2", className)}>
        <span className={cn({
            'w-2 h-2': size === 'small',
            'w-3 h-3': size === 'medium',
            'bg-green-500': isOnline,
            'bg-red-500': !isOnline,
        }, 'rounded-full')} />
        <span className={cn({
            'text-xs': size === 'small',
            'text-sm': size === 'medium',
            'text-green-400': isOnline,
            'text-red-400': !isOnline,
        }, 'uppercase font-medium')}>
            {isOnline ? 'Online' : 'Offline'}
        </span>
    </div>
)

StatusButton.displayName = 'StatusButton';
export default StatusButton;