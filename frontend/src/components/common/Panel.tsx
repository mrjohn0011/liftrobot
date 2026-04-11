import React from 'react';

type Props = {
    className?: string;
    bgClassName?: string;
}

const Panel: React.FC<React.PropsWithChildren<Props>> = ({ children, className, bgClassName = 'bg-gray-800' }) => (
    <div className={`flex xs:flex-1 ${bgClassName} py-3 px-6 rounded-lg shadow-xl ${className}`}>
        {children}
    </div>
)

Panel.displayName = 'Panel';
export default Panel;