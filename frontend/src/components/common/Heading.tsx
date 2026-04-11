import React, { type PropsWithChildren } from 'react';
import cn from 'classnames';

type Props = {
    level?: 1 | 2;
}

const Heading: React.FC<PropsWithChildren<Props>> = ({ children, level = 2 }) => (
    <div className={cn({
        'text-xl font-bold text-blue-400': level === 1,
        'text-lg font-semibold text-white': level === 2,
    }, "flex items-center")}>
        {children}
    </div>
)

Heading.displayName = 'Heading';
export default Heading;