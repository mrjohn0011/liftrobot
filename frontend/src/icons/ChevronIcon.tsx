type Props = { collapsed?: boolean };

export function ChevronIcon({ collapsed }: Props) {
    return (
        <svg xmlns="http://www.w3.org/2000/svg" className={`w-full h-full transition-transform duration-200 ${!collapsed ? 'rotate-90' : ''}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <path d="m9 6 6 6-6 6" />
        </svg>
    );
}
