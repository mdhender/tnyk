import { MinusIcon, PlusIcon } from '@heroicons/react/16/solid';
import { useEffect, useRef, useState } from 'react';

export type MapExit = {
    direction: number;
    name: string;
    terrain: string;
    destination: number;
    destinationName: string;
    days: number | null;
    sublocation: boolean;
};

export type MapPlace = {
    id: number;
    name: string;
    terrain: string;
    population: number;
    sublocation: boolean;
    exits: MapExit[];
};

type Node = {
    id: number;
    name: string;
    terrain: string;
    population: number;
    sublocation: boolean;
    known: boolean;
};

type Edge = { a: number; b: number; ab: boolean; ba: boolean; compass: boolean; days: number[] };

const steps: Record<number, [number, number]> = {
    1: [0, -1],
    2: [1, -1],
    3: [1, 0],
    4: [1, 1],
    5: [0, 1],
    6: [-1, 1],
    7: [-1, 0],
    8: [-1, -1],
};

const colors: Record<string, string> = {
    Ocean: '#bfdbfe',
    Steppe: '#fef08a',
    Forest: '#bbf7d0',
    Hills: '#fed7aa',
    Mountains: '#d6d3d1',
    Swamp: '#99f6e4',
    Desert: '#fde68a',
    River: '#a5f3fc',
    City: '#e9d5ff',
    Castle: '#e4e4e7',
    Tower: '#e4e4e7',
};

const boxWidth = 176;
const chipHeight = 18;
const margin = 24;

function boxHeight(subs: number) {
    return 50 + subs * chipHeight + (subs > 0 ? 6 : 0);
}

// Provinces go on a grid in the compass direction of the exits that reach them;
// cities, castles and towers are drawn inside the province that contains them.
function layout(places: MapPlace[], origin?: number) {
    const nodes = new Map<number, Node>();
    for (const p of places) {
        nodes.set(p.id, { ...p, known: true });
    }
    for (const p of places) {
        for (const x of p.exits) {
            if (!nodes.has(x.destination)) {
                nodes.set(x.destination, {
                    id: x.destination,
                    name: x.destinationName,
                    terrain: x.terrain,
                    population: 0,
                    sublocation: x.sublocation,
                    known: false,
                });
            }
        }
    }
    const links = places.flatMap((p) => p.exits.map((exit) => ({ from: p.id, to: exit.destination, exit })));

    const host = new Map<number, number>();
    for (let changed = true; changed;) {
        changed = false;
        for (const { from, to } of links) {
            for (const [a, b] of [
                [from, to],
                [to, from],
            ]) {
                if (!nodes.get(b)!.sublocation || host.has(b)) {
                    continue;
                }
                const root = nodes.get(a)!.sublocation ? host.get(a) : a;
                if (root !== undefined && root !== b) {
                    host.set(b, root);
                    changed = true;
                }
            }
        }
    }
    const cellOf = (id: number) => host.get(id) ?? id;

    const adjacent = new Map<number, [number, number, number][]>();
    for (const { from, to, exit } of links) {
        const step = steps[exit.direction];
        const [a, b] = [cellOf(from), cellOf(to)];
        if (!step || a === b) {
            continue;
        }
        adjacent.set(a, [...(adjacent.get(a) ?? []), [b, step[0], step[1]]]);
        adjacent.set(b, [...(adjacent.get(b) ?? []), [a, -step[0], -step[1]]]);
    }

    const ids = [...nodes.keys()].sort((a, b) => a - b);
    const cells = [...new Set(ids.map(cellOf))];
    const position = new Map<number, [number, number]>();
    const taken = new Set<string>();
    const nearestFree = (x: number, y: number): [number, number] => {
        for (let r = 0; ; r++) {
            for (let dy = -r; dy <= r; dy++) {
                for (let dx = -r; dx <= r; dx++) {
                    if (Math.max(Math.abs(dx), Math.abs(dy)) === r && !taken.has(`${x + dx},${y + dy}`)) {
                        return [x + dx, y + dy];
                    }
                }
            }
        }
    };
    const put = (id: number, [x, y]: [number, number]) => {
        position.set(id, [x, y]);
        taken.add(`${x},${y}`);
    };
    const start = origin !== undefined && nodes.has(origin) ? cellOf(origin) : cells[0];
    for (const seed of [start, ...cells.filter((c) => c !== start)]) {
        if (seed === undefined || position.has(seed)) {
            continue;
        }
        const placed = [...position.values()];
        put(
            seed,
            placed.length === 0
                ? [0, 0]
                : nearestFree(Math.max(...placed.map(([x]) => x)) + 2, Math.min(...placed.map(([, y]) => y))),
        );
        for (const queue = [seed]; queue.length > 0;) {
            const id = queue.shift()!;
            const [x, y] = position.get(id)!;
            for (const [next, dx, dy] of adjacent.get(id) ?? []) {
                if (!position.has(next)) {
                    put(next, nearestFree(x + dx, y + dy));
                    queue.push(next);
                }
            }
        }
    }

    const edges = new Map<string, Edge>();
    for (const { from, to, exit } of links) {
        const [a, b] = [cellOf(from), cellOf(to)];
        if (a === b) {
            continue;
        }
        const key = `${Math.min(a, b)}-${Math.max(a, b)}`;
        const edge = edges.get(key) ?? {
            a: Math.min(a, b),
            b: Math.max(a, b),
            ab: false,
            ba: false,
            compass: false,
            days: [],
        };
        if (a === edge.a) {
            edge.ab = true;
        } else {
            edge.ba = true;
        }
        edge.compass ||= exit.direction in steps;
        if (exit.days !== null && !edge.days.includes(exit.days)) {
            edge.days.push(exit.days);
        }
        edges.set(key, edge);
    }

    const subs = new Map<number, Node[]>();
    for (const id of ids) {
        if (host.has(id)) {
            subs.set(host.get(id)!, [...(subs.get(host.get(id)!) ?? []), nodes.get(id)!]);
        }
    }
    return { nodes, cells, position, edges: [...edges.values()], subs };
}

type View = { k: number; x: number; y: number };
type Point = { x: number; y: number };

const maxZoom = 3;

// Center content smaller than the frame; otherwise keep the frame covered by the map.
function bound(v: View, width: number, height: number, frameWidth: number, frameHeight: number): View {
    const axis = (pos: number, content: number, frame: number) =>
        content <= frame ? (frame - content) / 2 : Math.min(0, Math.max(frame - content, pos));
    return { k: v.k, x: axis(v.x, width * v.k, frameWidth), y: axis(v.y, height * v.k, frameHeight) };
}

export function WorldMap({ places, origin }: { places: MapPlace[]; origin?: number }) {
    const { nodes, cells, position, edges, subs } = layout(places, origin);
    const xs = cells.map((c) => position.get(c)![0]);
    const ys = cells.map((c) => position.get(c)![1]);
    const [minX, minY] = [Math.min(...xs), Math.min(...ys)];
    const tallest = Math.max(...cells.map((c) => boxHeight(subs.get(c)?.length ?? 0)));
    const [stepX, stepY] = [boxWidth + 64, tallest + 64];
    const width = (Math.max(...xs) - minX) * stepX + boxWidth + margin * 2;
    const height = (Math.max(...ys) - minY) * stepY + tallest + margin * 2;

    const frame = useRef<HTMLDivElement>(null);
    const pointers = useRef(new Map<number, Point>());
    const [size, setSize] = useState<{ w: number; h: number } | null>(null);
    const [view, setView] = useState<View | null>(null);
    const fit = size ? Math.min(size.w / width, size.h / height, 1) : 1;
    const fitted = () => (size ? bound({ k: fit, x: 0, y: 0 }, width, height, size.w, size.h) : null);
    const empty = cells.length === 0;

    useEffect(() => {
        const el = frame.current;
        if (!el) {
            return;
        }
        const observer = new ResizeObserver(([entry]) =>
            setSize({ w: entry.contentRect.width, h: entry.contentRect.height }),
        );
        observer.observe(el);
        return () => observer.disconnect();
    }, [empty]);

    useEffect(() => {
        setView(fitted());
    }, [width, height, size?.w, size?.h]);

    // Moves the map so the content under `from` ends up under `to` at the new zoom.
    const move = (v: View, factor: number, from: Point, to: Point): View => {
        const k = Math.min(maxZoom, Math.max(fit, v.k * factor));
        return bound(
            { k, x: to.x - ((from.x - v.x) * k) / v.k, y: to.y - ((from.y - v.y) * k) / v.k },
            width,
            height,
            size!.w,
            size!.h,
        );
    };
    const zoomCenter = (factor: number) =>
        setView(
            (v) => v && size && move(v, factor, { x: size.w / 2, y: size.h / 2 }, { x: size.w / 2, y: size.h / 2 }),
        );

    useEffect(() => {
        const el = frame.current;
        if (!el || !view || !size) {
            return;
        }
        const onWheel = (event: WheelEvent) => {
            const r = el.getBoundingClientRect();
            const at = { x: event.clientX - r.left, y: event.clientY - r.top };
            const next = move(view, Math.exp(-event.deltaY * (event.ctrlKey ? 0.01 : 0.002)), at, at);
            // Let the page scroll once the map cannot zoom any further.
            if (next.k !== view.k) {
                event.preventDefault();
                setView(next);
            }
        };
        el.addEventListener('wheel', onWheel, { passive: false });
        return () => el.removeEventListener('wheel', onWheel);
    });

    const local = (event: React.PointerEvent): Point => {
        const r = frame.current!.getBoundingClientRect();
        return { x: event.clientX - r.left, y: event.clientY - r.top };
    };
    const centroid = (points: Point[]) => ({
        x: points.reduce((s, p) => s + p.x, 0) / points.length,
        y: points.reduce((s, p) => s + p.y, 0) / points.length,
    });
    const spread = (points: Point[]) =>
        points.length < 2 ? 1 : Math.hypot(points[0].x - points[1].x, points[0].y - points[1].y);
    const onPointerMove = (event: React.PointerEvent) => {
        if (!pointers.current.has(event.pointerId)) {
            return;
        }
        const before = [...pointers.current.values()].slice(0, 2);
        pointers.current.set(event.pointerId, local(event));
        const after = [...pointers.current.values()].slice(0, 2);
        setView((v) => v && move(v, spread(after) / spread(before), centroid(before), centroid(after)));
    };
    const release = (event: React.PointerEvent) => pointers.current.delete(event.pointerId);

    if (empty) {
        return null;
    }
    const box = (id: number) => {
        const [x, y] = position.get(id)!;
        const h = boxHeight(subs.get(id)?.length ?? 0);
        return {
            cx: margin + boxWidth / 2 + (x - minX) * stepX,
            cy: margin + tallest / 2 + (y - minY) * stepY,
            hw: boxWidth / 2,
            hh: h / 2,
        };
    };
    const rim = (from: ReturnType<typeof box>, to: ReturnType<typeof box>, gap: number) => {
        const [dx, dy] = [to.cx - from.cx, to.cy - from.cy];
        const t = Math.min(dx ? from.hw / Math.abs(dx) : Infinity, dy ? from.hh / Math.abs(dy) : Infinity);
        const len = Math.hypot(dx, dy);
        return [from.cx + dx * t + (dx / len) * gap, from.cy + dy * t + (dy / len) * gap];
    };
    const terrains = [...new Set([...nodes.values()].map((n) => n.terrain))].sort();

    return (
        <div>
            <div
                ref={frame}
                className="relative cursor-grab touch-none overflow-hidden rounded-xl border border-zinc-950/10 bg-zinc-50 select-none active:cursor-grabbing dark:border-white/10 dark:bg-zinc-900"
                style={{ height: `min(${height + 2}px, 70vh)` }}
                onPointerDown={(event) => {
                    if ((event.target as Element).closest('button')) {
                        return;
                    }
                    event.currentTarget.setPointerCapture(event.pointerId);
                    pointers.current.set(event.pointerId, local(event));
                }}
                onPointerMove={onPointerMove}
                onPointerUp={release}
                onPointerCancel={release}
            >
                <div className="absolute top-2 right-2 z-10 flex items-center gap-1 rounded-lg border border-zinc-950/10 bg-white/90 p-1 text-xs text-zinc-700 shadow-sm dark:border-white/10 dark:bg-zinc-800/90 dark:text-zinc-200">
                    <button
                        type="button"
                        aria-label="Zoom out"
                        disabled={!view || view.k <= fit}
                        onClick={() => zoomCenter(1 / 1.25)}
                        className="rounded-md p-1 hover:bg-zinc-950/5 disabled:opacity-40 dark:hover:bg-white/10"
                    >
                        <MinusIcon className="size-4" />
                    </button>
                    <span className="w-10 text-center tabular-nums">{Math.round((view?.k ?? 1) * 100)}%</span>
                    <button
                        type="button"
                        aria-label="Zoom in"
                        disabled={!view || view.k >= maxZoom}
                        onClick={() => zoomCenter(1.25)}
                        className="rounded-md p-1 hover:bg-zinc-950/5 disabled:opacity-40 dark:hover:bg-white/10"
                    >
                        <PlusIcon className="size-4" />
                    </button>
                    <button
                        type="button"
                        onClick={() => setView(fitted())}
                        className="rounded-md px-2 py-1 hover:bg-zinc-950/5 dark:hover:bg-white/10"
                    >
                        Fit
                    </button>
                </div>
                <svg
                    width="100%"
                    height="100%"
                    role="img"
                    aria-label="Map of places and exits"
                    className="font-sans"
                    style={{ visibility: view ? undefined : 'hidden' }}
                >
                    <defs>
                        <marker
                            id="world-map-arrow"
                            viewBox="0 0 10 10"
                            refX="9"
                            refY="5"
                            markerWidth="7"
                            markerHeight="7"
                            orient="auto-start-reverse"
                        >
                            <path d="M0,0 L10,5 L0,10 z" fill="#71717a" />
                        </marker>
                    </defs>
                    <g transform={view ? `translate(${view.x} ${view.y}) scale(${view.k})` : undefined}>
                        {edges.map((edge) => {
                            const [a, b] = [box(edge.a), box(edge.b)];
                            const oneWay = edge.ab !== edge.ba && nodes.get(edge.ab ? edge.b : edge.a)!.known;
                            const [x1, y1] = rim(a, b, 2);
                            const [x2, y2] = rim(b, a, 2);
                            const label = edge.days.map((d) => `${d}d`).join(' / ');
                            return (
                                <g key={`${edge.a}-${edge.b}`}>
                                    <line
                                        x1={x1}
                                        y1={y1}
                                        x2={x2}
                                        y2={y2}
                                        stroke="#71717a"
                                        strokeWidth={2}
                                        strokeDasharray={edge.compass ? undefined : '6 4'}
                                        markerEnd={oneWay && edge.ab ? 'url(#world-map-arrow)' : undefined}
                                        markerStart={oneWay && edge.ba ? 'url(#world-map-arrow)' : undefined}
                                    />
                                    {label && (
                                        <g transform={`translate(${(x1 + x2) / 2} ${(y1 + y2) / 2})`}>
                                            <rect
                                                x={-label.length * 3.5 - 5}
                                                y={-9}
                                                width={label.length * 7 + 10}
                                                height={18}
                                                rx={9}
                                                fill="#ffffff"
                                                stroke="#d4d4d8"
                                            />
                                            <text
                                                textAnchor="middle"
                                                dominantBaseline="central"
                                                fontSize={11}
                                                fill="#3f3f46"
                                            >
                                                {label}
                                            </text>
                                        </g>
                                    )}
                                </g>
                            );
                        })}
                        {cells.map((id) => {
                            const node = nodes.get(id)!;
                            const { cx, cy, hw, hh } = box(id);
                            const [left, top] = [cx - hw, cy - hh];
                            const inside = subs.get(id) ?? [];
                            return (
                                <g key={id}>
                                    <title>{`${node.name} [${id}]`}</title>
                                    <rect
                                        x={left}
                                        y={top}
                                        width={boxWidth}
                                        height={hh * 2}
                                        rx={10}
                                        fill={node.known ? (colors[node.terrain] ?? '#f4f4f5') : '#f4f4f5'}
                                        stroke={node.known ? '#52525b' : '#a1a1aa'}
                                        strokeWidth={id === origin ? 3 : 1.5}
                                        strokeDasharray={node.known ? undefined : '5 4'}
                                    />
                                    <text
                                        x={cx}
                                        y={top + 21}
                                        textAnchor="middle"
                                        fontSize={13}
                                        fontWeight={600}
                                        fill="#18181b"
                                        fontStyle={node.known ? undefined : 'italic'}
                                    >
                                        {id === origin ? '★ ' : ''}
                                        {node.name}
                                    </text>
                                    <text x={cx} y={top + 38} textAnchor="middle" fontSize={11} fill="#52525b">
                                        {node.terrain} ·{' '}
                                        {node.known ? `pop ${node.population.toLocaleString()}` : 'unexplored'} · [{id}]
                                    </text>
                                    {inside.map((sub, i) => (
                                        <g key={sub.id}>
                                            <title>{`${sub.name} [${sub.id}]`}</title>
                                            <rect
                                                x={left + 8}
                                                y={top + 48 + i * chipHeight}
                                                width={boxWidth - 16}
                                                height={chipHeight - 3}
                                                rx={4}
                                                fill={sub.known ? (colors[sub.terrain] ?? '#f4f4f5') : '#f4f4f5'}
                                                stroke={sub.known ? '#71717a' : '#a1a1aa'}
                                                strokeWidth={sub.id === origin ? 2 : 1}
                                                strokeDasharray={sub.known ? undefined : '3 3'}
                                            />
                                            <text
                                                x={cx}
                                                y={top + 48 + i * chipHeight + (chipHeight - 3) / 2}
                                                textAnchor="middle"
                                                dominantBaseline="central"
                                                fontSize={11}
                                                fill="#27272a"
                                                fontStyle={sub.known ? undefined : 'italic'}
                                            >
                                                {sub.id === origin ? '★ ' : ''}
                                                {sub.name} · {sub.terrain}
                                            </text>
                                        </g>
                                    ))}
                                </g>
                            );
                        })}
                    </g>
                </svg>
            </div>
            <ul className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-xs text-zinc-600 dark:text-zinc-400">
                {terrains.map((terrain) => (
                    <li key={terrain} className="flex items-center gap-1.5">
                        <span
                            className="size-3 rounded-sm border border-zinc-950/20"
                            style={{ backgroundColor: colors[terrain] ?? '#f4f4f5' }}
                        />
                        {terrain}
                    </li>
                ))}
                <li>Unlabeled line: travel time depends on the traveling stack</li>
                <li>Dashed box: seen only as an exit</li>
                <li>Dashed line: named exit</li>
                <li>Arrow: one-way</li>
            </ul>
        </div>
    );
}
