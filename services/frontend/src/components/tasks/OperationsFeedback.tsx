import React, { useEffect, useRef, useState } from 'react';
import { AlertCircle, CheckCircle2, ChevronDown, ChevronUp, Clipboard, GripHorizontal, LoaderCircle, LocateFixed, Minus, X, Gauge, HardDrive, Clock } from 'lucide-react';
import { useOperations } from '@/components/tasks/useOperations';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/tasks/TaskProgress';
import { cn } from '@/lib/utils';

const AUTO_HIDE_FINISHED_MS = 8000;
const POSITION_STORAGE_KEY = 'bindnet:operations-feedback-position';
const DEFAULT_MARGIN = 16;
const DRAG_THRESHOLD = 4;

const STATUS_STYLES = {
  running: {
    icon: <LoaderCircle size={15} className="animate-spin text-slate-600 dark:text-zinc-300" />,
    label: 'A processar',
    text: 'text-slate-600 dark:text-zinc-300',
    bar: 'bg-slate-900 dark:bg-zinc-100',
  },
  success: {
    icon: <CheckCircle2 size={15} className="text-emerald-600" />,
    label: 'Concluído',
    text: 'text-emerald-700 dark:text-emerald-300',
    bar: 'bg-emerald-600',
  },
  error: {
    icon: <AlertCircle size={15} className="text-rose-600" />,
    label: 'Falhou',
    text: 'text-rose-700 dark:text-rose-300',
    bar: 'bg-rose-600',
  },
} as const;

const PHASE_STYLES = {
  preparing: { label: 'Preparando', className: 'bg-slate-100 text-slate-600 dark:bg-zinc-800 dark:text-zinc-400' },
  transferring: { label: 'Transferindo', className: 'bg-blue-50 text-blue-700 dark:bg-blue-950/30 dark:text-blue-300' },
  finalizing: { label: 'Finalizando', className: 'bg-amber-50 text-amber-700 dark:bg-amber-950/30 dark:text-amber-300' },
  done: { label: 'Concluído', className: 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-300' },
} as const;

function formatElapsed(startedAt: number, finishedAt?: number) {
  const seconds = Math.max(1, Math.round(((finishedAt ?? Date.now()) - startedAt) / 1000));
  if (seconds < 60) return `${seconds}s`;
  return `${Math.floor(seconds / 60)}m ${seconds % 60}s`;
}

function buildCopyText(op: { label: string; detail?: string; error?: string; logs?: string[] }) {
  return [
    op.label,
    op.detail,
    op.error,
    ...(op.logs ?? []),
  ].filter(Boolean).join('\n');
}

function readStoredPosition() {
  try {
    const raw = localStorage.getItem(POSITION_STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as { x?: number; y?: number };
    if (typeof parsed.x !== 'number' || typeof parsed.y !== 'number') return null;

    return { x: parsed.x, y: parsed.y };
  } catch {
    return null;
  }
}

function clampPosition(position: { x: number; y: number }, width: number, height: number) {
  const maxX = Math.max(DEFAULT_MARGIN, window.innerWidth - width - DEFAULT_MARGIN);
  const maxY = Math.max(DEFAULT_MARGIN, window.innerHeight - height - DEFAULT_MARGIN);

  return {
    x: Math.min(Math.max(DEFAULT_MARGIN, position.x), maxX),
    y: Math.min(Math.max(DEFAULT_MARGIN, position.y), maxY),
  };
}

export function OperationsFeedback() {
  const { operations: allOperations, dismissOperation, clearFinished, panelOpenVersion } = useOperations();
  const [collapsed, setCollapsed] = useState(false);
  const [position, setPosition] = useState<{ x: number; y: number } | null>(() => readStoredPosition());
  const shellRef = useRef<HTMLDivElement | null>(null);
  const dragRef = useRef<{
    startX: number;
    startY: number;
    originX: number;
    originY: number;
    moved: boolean;
  } | null>(null);

  const operations = allOperations.filter((operation) => !operation.hidden);

  useEffect(() => { if (panelOpenVersion) setCollapsed(false); }, [panelOpenVersion]);

  // Auto-dismiss successful operations after a delay
  useEffect(() => {
    const successOps = allOperations.filter((op) => op.status === 'success' && op.finishedAt);
    if (successOps.length === 0) return;
    const timeouts = successOps.map((op) =>
      setTimeout(() => dismissOperation(op.id), AUTO_HIDE_FINISHED_MS - (Date.now() - (op.finishedAt ?? Date.now()))),
    );
    return () => { timeouts.forEach(clearTimeout); };
  }, [allOperations, dismissOperation]);

  useEffect(() => {
    const handleResize = () => {
      const rect = shellRef.current?.getBoundingClientRect();
      if (!rect) return;
      setPosition((current) => current ? clampPosition(current, rect.width, rect.height) : current);
    };

    window.addEventListener('resize', handleResize);
    return () => window.removeEventListener('resize', handleResize);
  }, []);

  useEffect(() => {
    try {
      if (position) localStorage.setItem(POSITION_STORAGE_KEY, JSON.stringify(position));
      else localStorage.removeItem(POSITION_STORAGE_KEY);
    } catch { /* The panel can still move when browser storage is unavailable. */ }
  }, [position]);

  if (operations.length === 0) return null;

  const runningCount = operations.filter((op) => op.status === 'running').length;
  const errorCount = operations.filter((op) => op.status === 'error').length;
  const summaryLabel = runningCount > 0
    ? `${runningCount} ${'em execução'} · ${operations.length - runningCount} ${'concluídas'}`
    : errorCount > 0
      ? `${errorCount} ${'com erro'} · ${operations.length} ${'operações'}`
      : `${operations.length} ${'operações'}`;
  const shellWidth = collapsed
    ? 'w-[min(260px,calc(100vw-2rem))]'
    : 'w-[min(520px,calc(100vw-2rem))]';
  const shellStyle = position ? { left: position.x, top: position.y } : undefined;

  const handleDragStart = (event: React.PointerEvent<HTMLButtonElement>) => {
    if (event.button !== 0) return;
    const rect = shellRef.current?.getBoundingClientRect();
    if (!rect) return;

    dragRef.current = {
      startX: event.clientX,
      startY: event.clientY,
      originX: rect.left,
      originY: rect.top,
      moved: false,
    };
    event.currentTarget.setPointerCapture(event.pointerId);
  };

  const handleDragMove = (event: React.PointerEvent<HTMLButtonElement>) => {
    const drag = dragRef.current;
    const rect = shellRef.current?.getBoundingClientRect();
    if (!drag || !rect) return;

    const deltaX = event.clientX - drag.startX;
    const deltaY = event.clientY - drag.startY;
    if (!drag.moved && Math.hypot(deltaX, deltaY) < DRAG_THRESHOLD) return;

    drag.moved = true;
    setPosition(clampPosition({ x: drag.originX + deltaX, y: drag.originY + deltaY }, rect.width, rect.height));
  };

  const handleDragEnd = (event: React.PointerEvent<HTMLButtonElement>) => {
    event.currentTarget.releasePointerCapture(event.pointerId);
  };

  const resetPosition = (event: React.MouseEvent<HTMLButtonElement>) => {
    event.stopPropagation();
    dragRef.current = null;
    setPosition(null);
  };

  return (
    <div
      ref={shellRef}
      data-operations-feedback
      className={cn(
        // Above dialogs and their overlay (z-50): an operation started from a dialog must stay readable and usable.
        'pointer-events-none fixed z-[60] flex flex-col items-end gap-2 transition-[width] duration-200',
        shellWidth,
        position ? '' : 'bottom-4 right-4',
      )}
      style={shellStyle}
    >
      <div className={cn(
        'pointer-events-auto w-full overflow-hidden border border-slate-200 bg-white shadow-lg shadow-slate-950/10 dark:border-zinc-800 dark:bg-zinc-950',
        collapsed ? 'rounded-full' : 'rounded-lg',
      )}>
        <div className={cn('flex w-full items-center justify-between gap-4', collapsed ? 'px-3 py-2' : 'border-b border-slate-200 px-4 py-3 dark:border-zinc-800')}>
          <button type="button"
          onPointerDown={handleDragStart}
          onPointerMove={handleDragMove}
          onPointerUp={handleDragEnd}
          onPointerCancel={handleDragEnd}
          onClick={() => {
            if (dragRef.current?.moved) {
              dragRef.current = null;
              return;
            }
            dragRef.current = null;
            setCollapsed((v) => !v);
          }}
            aria-expanded={!collapsed}
            className="flex min-w-0 flex-1 cursor-grab select-none items-center rounded-md text-left active:cursor-grabbing"
          >
          <div className="flex min-w-0 items-center gap-2">
            <GripHorizontal size={collapsed ? 12 : 14} className="shrink-0 text-slate-300 dark:text-zinc-600" />
            {runningCount > 0 ? (
              <LoaderCircle size={collapsed ? 13 : 14} className="shrink-0 animate-spin text-slate-600 dark:text-zinc-300" />
            ) : errorCount > 0 ? (
              <AlertCircle size={collapsed ? 13 : 14} className="shrink-0 text-rose-600" />
            ) : (
              <CheckCircle2 size={collapsed ? 13 : 14} className="shrink-0 text-emerald-600" />
            )}
            <span className={cn('font-semibold text-slate-900 dark:text-zinc-100', collapsed ? 'text-xs' : 'text-sm')}>
              {'Operações'}
            </span>
            <span className={cn('min-w-0 truncate text-slate-500 dark:text-zinc-400', collapsed ? 'text-[10px]' : 'text-[11px]')}>
              {summaryLabel}
            </span>
          </div>
          </button>
          <div className="flex shrink-0 items-center gap-1">
            {runningCount === 0 && !collapsed && (
              <button
                type="button"
                onClick={(e) => { e.stopPropagation(); clearFinished(); }}
                className="rounded-md px-2 py-1 text-[10px] font-medium text-slate-500 hover:bg-slate-100 hover:text-slate-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
              >
                {'Limpar'}
              </button>
            )}
            {position ? (
              <button
                type="button"
                onClick={resetPosition}
                className="flex h-7 w-7 items-center justify-center rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:text-zinc-500 dark:hover:bg-zinc-800 dark:hover:text-zinc-200"
                title={'Repor posição'}
                aria-label={'Repor posição'}
              >
                <LocateFixed size={14} />
              </button>
            ) : null}
            <button type="button" onClick={() => setCollapsed((value) => !value)} aria-expanded={!collapsed} aria-label={collapsed ? 'Expandir operações' : 'Recolher operações'} className="flex h-7 w-7 items-center justify-center rounded-md text-slate-400 hover:bg-slate-100 dark:hover:bg-zinc-800">
              {collapsed ? <ChevronUp size={15} /> : <ChevronDown size={15} />}
            </button>
          </div>
        </div>
        {!collapsed && (
          <div className="max-h-[70vh] overflow-y-auto">
            {operations.map((op) => {
              const style = STATUS_STYLES[op.status];
              const isError = op.status === 'error';
              const visibleLogs = op.logs?.slice(isError ? -10 : -4) ?? [];
              const itemLabel = op.status === 'running' ? (op.itemLabel || (op.volumeIndex && op.volumeTotal ? `${op.phase === 'preparing' ? 'Preparação do volume' : 'Volume'} ${op.volumeIndex}/${op.volumeTotal}` : op.detail ? 'Etapa atual' : undefined)) : undefined;
              const itemProgress = typeof op.itemProgress === 'number' && Number.isFinite(op.itemProgress) ? Math.max(0, Math.min(100, op.itemProgress)) : undefined;
              return (
                <div key={op.id} className="border-b border-slate-100 px-4 py-3 last:border-0 dark:border-zinc-900">
                  <div className="flex items-start gap-3">
                    <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-slate-200 bg-slate-50 dark:border-zinc-800 dark:bg-zinc-900">
                      {style.icon}
                    </div>
                    <div className="min-w-0 flex-1">
                      <div className="flex min-w-0 items-start justify-between gap-3">
                        <div className="min-w-0">
                          <div className="min-w-0 truncate text-sm font-semibold text-slate-900 dark:text-zinc-100">{op.label}</div>
                          {op.detail && (
                            <div className="mt-1 [overflow-wrap:anywhere] text-xs font-medium leading-5 text-slate-600 dark:text-zinc-400" title={op.detail}>{op.detail}</div>
                          )}
                          {op.phase && (
                            <div className="mt-1.5 flex flex-wrap items-center gap-2">
                              <span className={cn('inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide', PHASE_STYLES[op.phase].className)}>
                                {PHASE_STYLES[op.phase].label}
                              </span>
                              {op.volumeSize && (
                                <span className="inline-flex items-center gap-1 text-[10px] font-medium text-slate-500 dark:text-zinc-400">
                                  <HardDrive size={10} />
                                  {op.volumeSize}
                                </span>
                              )}
                              {op.speed && (
                                <span className="inline-flex items-center gap-1 text-[10px] font-medium text-slate-500 dark:text-zinc-400">
                                  <Gauge size={10} />
                                  {op.speed}
                                </span>
                              )}
                            </div>
                          )}
                          {(op.eta || op.totalEta) && (
                            <div className="mt-1 flex flex-wrap items-center gap-2">
                              <Clock size={10} className="shrink-0 text-slate-400 dark:text-zinc-500" />
                              {op.eta && (
                                <span className="text-[10px] font-medium text-slate-500 dark:text-zinc-400">
                                  {'Volume:'} ~{op.eta}
                                </span>
                              )}
                              {op.eta && op.totalEta && (
                                <span className="text-[10px] text-slate-300 dark:text-zinc-600">·</span>
                              )}
                              {op.totalEta && (
                                <span className="text-[10px] font-medium text-slate-500 dark:text-zinc-400">
                                  {'Total:'} ~{op.totalEta}
                                </span>
                              )}
                            </div>
                          )}
                        </div>
                        <div className="flex shrink-0 flex-col items-end gap-1">
                          <span className={cn('text-[10px] font-semibold uppercase', style.text)}>{style.label}</span>
                          <span className="text-[10px] font-medium text-slate-400 dark:text-zinc-500">{formatElapsed(op.startedAt, op.finishedAt)}</span>
                        </div>
                      </div>
                    </div>
                    <div className="flex shrink-0 items-center gap-1">
                      {(op.logs?.length || op.error) ? (
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8 shrink-0 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-zinc-800 dark:hover:text-zinc-200"
                          title={'Copiar detalhes'}
                          onClick={() => void navigator.clipboard?.writeText(buildCopyText(op))}
                        >
                          <Clipboard size={14} />
                        </Button>
                      ) : null}
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8 shrink-0 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-zinc-800 dark:hover:text-zinc-200"
                        onClick={() => dismissOperation(op.id)}
                        title={op.status === 'running' ? 'Ocultar operação' : 'Remover operação'}
                      >
                        {op.status === 'running' ? <Minus size={14} /> : <X size={14} />}
                      </Button>
                    </div>
                  </div>
                  {(itemLabel || typeof op.progress === 'number') && <div className="mt-3 space-y-2 pl-11">
                    {itemLabel && <div><div className="mb-1 flex justify-between gap-2 text-[10px] font-semibold text-slate-500 dark:text-zinc-400"><span>{itemLabel}</span><span>{itemProgress === undefined ? 'Em andamento' : `${Math.round(itemProgress)}%`}</span></div>{itemProgress === undefined ? <div role="progressbar" aria-label={itemLabel} className="h-1.5 overflow-hidden rounded-full bg-slate-200 dark:bg-zinc-800"><div className="h-full w-1/3 animate-pulse rounded-full bg-sky-500" /></div> : <Progress aria-label={itemLabel} value={itemProgress} indicatorClassName="bg-sky-500" className="h-1.5 bg-slate-200 dark:bg-zinc-800" />}</div>}
                    {typeof op.progress === 'number' && <div><div className="mb-1 flex justify-between text-[10px] font-semibold text-slate-500 dark:text-zinc-400"><span>{'Progresso total'}</span><span>{Math.round(op.progress)}%</span></div><Progress aria-label={'Progresso total'} value={op.progress} indicatorClassName={style.bar} className="h-1.5 bg-slate-200 dark:bg-zinc-800" /></div>}
                  </div>}
                  {op.error && (
                    <div className="ml-11 mt-3 [overflow-wrap:anywhere] rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-xs font-medium leading-relaxed text-rose-800 dark:border-rose-900/50 dark:bg-rose-950/20 dark:text-rose-200">
                      {op.error}
                    </div>
                  )}
                  {visibleLogs.length ? (
                    <div className={cn(
                      'ml-11 mt-3 max-h-32 overflow-auto rounded-md border px-3 py-2 font-mono',
                      isError
                        ? 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/20 dark:text-rose-200'
                        : 'border-slate-200 bg-slate-50 text-slate-600 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-300',
                    )}>
                      {visibleLogs.map((log, index) => (
                        <div
                          key={`${op.id}-${index}-${log}`}
                          className={cn(
                            'whitespace-pre-wrap break-words text-[11px] leading-5',
                            isError ? 'text-rose-800 dark:text-rose-200' : 'text-slate-600 dark:text-zinc-300',
                          )}
                          title={log}
                        >
                          {log}
                        </div>
                      ))}
                    </div>
                  ) : null}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
