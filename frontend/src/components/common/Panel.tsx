import React from 'react';
import cn from 'classnames';

type Props = {
    className?: string;
    bgClassName?: string;
    onClick?: React.MouseEventHandler<HTMLDivElement>;
}

const Panel: React.FC<React.PropsWithChildren<Props>> = ({ children, className, bgClassName = 'bg-gray-800', onClick }) => (
    <div className={cn({
        'cursor-pointer select-none': !!onClick,
    }, `flex xs:flex-1 ${bgClassName} py-3 px-6 rounded-lg shadow-xl ${className}`)} onClick={onClick}>
        {children}
    </div>
)

Panel.displayName = 'Panel';
export default Panel;