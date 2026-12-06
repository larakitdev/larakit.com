import { geometry } from './parts-geometry';

type Props = {
    active: string;
    onSelect: (part: string) => void;
};

/**
 * The Larakit mark taken apart. Hovering a block slides it forward and fades
 * the others. The pointer is tracked by still shapes drawn over the blocks, so
 * a moving block never slips out from under it.
 */
export default function PartsDiagram({ active, onSelect }: Props) {
    const state = (key: string) => (active === key ? 'on' : active ? 'dim' : 'idle');

    return (
        <svg
            role="img"
            aria-label="The Larakit mark taken apart: seven blocks, one for each part"
            viewBox={geometry.viewBox}
            className="block h-auto w-full overflow-visible"
        >
            <defs>
                <filter id="part-soft" x="-40%" y="-40%" width="180%" height="180%">
                    <feGaussianBlur stdDeviation="7" />
                </filter>
                <linearGradient id="part-top" x1="0" y1="0" x2="1" y2="1">
                    <stop offset="0" stopColor="#8af2c0" />
                    <stop offset="1" stopColor="#5fdca0" />
                </linearGradient>
                <linearGradient id="part-left" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0" stopColor="#22c983" />
                    <stop offset="1" stopColor="#14a466" />
                </linearGradient>
                <linearGradient id="part-right" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0" stopColor="#109a5f" />
                    <stop offset="1" stopColor="#0a6e43" />
                </linearGradient>
            </defs>

            <ellipse
                cx={geometry.floor.cx}
                cy={geometry.floor.cy}
                rx="150"
                ry="62"
                fill="#0c1a14"
                opacity="0.12"
                filter="url(#part-soft)"
            />

            {geometry.leaders.map((leader) => {
                const s = state(leader.key);
                return (
                    <g key={leader.key}>
                        <path
                            className="part-line"
                            d={leader.d}
                            fill="none"
                            strokeWidth="1"
                            style={{ stroke: s === 'on' ? 'var(--link)' : 'var(--line-3)' }}
                        />
                        <text
                            className="part-label"
                            x={leader.x}
                            y={leader.y}
                            textAnchor={leader.anchor}
                            fontSize="17"
                            fontWeight="600"
                            style={{ fill: s === 'on' ? 'var(--link)' : s === 'dim' ? 'var(--faint)' : 'var(--fg)' }}
                        >
                            {leader.name}
                        </text>
                    </g>
                );
            })}

            {geometry.cubes.map((cube) => {
                const s = state(cube.key);
                return (
                    <g key={cube.key}>
                        <polygon
                            className="part-shadow"
                            points={cube.shadow}
                            fill="#0c1a14"
                            filter="url(#part-soft)"
                            opacity={s === 'on' ? 0.15 : s === 'dim' ? 0.2 : 0.4}
                        />
                        <g
                            className="part-cube"
                            pointerEvents="none"
                            style={{
                                transform: s === 'on' ? 'translate(22px, 12.7px)' : 'none',
                                filter:
                                    s === 'dim'
                                        ? 'saturate(0.45) brightness(1.08)'
                                        : s === 'on'
                                          ? 'brightness(1.06) drop-shadow(0 10px 12px rgba(12, 26, 20, 0.28))'
                                          : 'none',
                            }}
                        >
                            <polygon points={cube.right} fill="url(#part-right)" />
                            <polygon points={cube.left} fill="url(#part-left)" />
                            <polygon points={cube.top} fill="url(#part-top)" />
                            <polyline
                                points={cube.highlight}
                                fill="none"
                                stroke="#ffffff"
                                strokeOpacity="0.55"
                                strokeWidth="1.2"
                                strokeLinejoin="round"
                            />
                            <polygon
                                points={cube.outline}
                                fill="none"
                                stroke="#0c1a14"
                                strokeOpacity="0.5"
                                strokeWidth="1"
                                strokeLinejoin="round"
                            />
                        </g>
                    </g>
                );
            })}

            <g onMouseLeave={() => onSelect('')}>
                {geometry.cubes.map((cube) => (
                    <polygon
                        key={cube.key}
                        points={cube.outline}
                        fill="#000000"
                        fillOpacity="0"
                        pointerEvents="all"
                        className="cursor-pointer"
                        onMouseEnter={() => onSelect(cube.key)}
                    />
                ))}
            </g>
        </svg>
    );
}
