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
    icon: <LoaderCircle size={15} className="animate-spin text-muted-foreground" />,
    label: 'A processar',
    text: 'text-muted-foreground',
    bar: 'bg-primary',
  },
  success: {
    icon: <CheckCircle2 size={15} className="text-success" />,
    label: 'Concluído',
    text: 'text-success',
    bar: 'bg-success',
  },
  error: {
    icon: <AlertCircle size={15} className="text-destructive" />,
    label: 'Falhou',
    text: 'text-destructive',
    bar: 'bg-destructive',
  },
} as const;

const PHASE_STYLES = {
  preparing: { label: 'Preparando', className: 'bg-muted text-muted-foreground' },
  transferring: { label: 'Transferindo', className: 'bg-primary/10 text-primary' },
  finalizing: { label: 'Finalizando', className: 'bg-warning/10 text-warning' },
  done: { label: 'Concluído', className: 'bg-success/10 text-success' },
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
        'pointer-events-auto w-full overflow-hidden border bg-popover text-popover-foreground shadow-elevated',
        collapsed ? 'rounded-full' : 'rounded-xl',
      )}>
        <div className={cn('flex w-full items-center justify-between gap-2', collapsed ? 'px-3 py-0.5' : 'border-b px-4 py-2')}>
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
            <GripHorizontal size={collapsed ? 12 : 14} className="shrink-0 text-muted-foreground/50" />
            {runningCount > 0 ? (
              <LoaderCircle size={collapsed ? 13 : 14} className="shrink-0 animate-spin text-muted-foreground" />
            ) : errorCount > 0 ? (
              <AlertCircle size={collapsed ? 13 : 14} className="shrink-0 text-destructive" />
            ) : (
              <CheckCircle2 size={collapsed ? 13 : 14} className="shrink-0 text-success" />
            )}
            <span className={cn('font-semibold text-foreground', collapsed ? 'text-xs' : 'text-sm')}>
              {'Operações'}
            </span>
            <span className={cn('min-w-0 truncate text-muted-foreground', collapsed ? 'text-xs' : 'text-xs')}>
              {summaryLabel}
            </span>
          </div>
          </button>
          <div className="flex shrink-0 items-center gap-1">
            {runningCount === 0 && !collapsed && (
              <button
                type="button"
                onClick={(e) => { e.stopPropagation(); clearFinished(); }}
                className="min-h-9 rounded-md px-2 text-xs font-medium text-muted-foreground hover:bg-accent hover:text-foreground"
              >
                {'Limpar'}
              </button>
            )}
            {position ? (
              <button
                type="button"
                onClick={resetPosition}
                className="flex h-9 w-9 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground"
                title={'Repor posição'}
                aria-label={'Repor posição'}
              >
                <LocateFixed size={14} />
              </button>
            ) : null}
            <button type="button" onClick={() => setCollapsed((value) => !value)} aria-expanded={!collapsed} aria-label={collapsed ? 'Expandir operações' : 'Recolher operações'} className="flex h-9 w-9 items-center justify-center rounded-md text-muted-foreground hover:bg-accent">
              {collapsed ? <ChevronUp size={15} /> : <ChevronDown size={15} />}
            </button>
          </div>
        </div>
        {!collapsed && (
          <div className="max-h-[70dvh] overflow-y-auto">
            {operations.map((op) => {
              const style = STATUS_STYLES[op.status];
              const isError = op.status === 'error';
              const visibleLogs = op.logs?.slice(isError ? -10 : -4) ?? [];
              const itemLabel = op.status === 'running' ? (op.itemLabel || (op.volumeIndex && op.volumeTotal ? `${op.phase === 'preparing' ? 'Preparação do volume' : 'Volume'} ${op.volumeIndex}/${op.volumeTotal}` : op.detail ? 'Etapa atual' : undefined)) : undefined;
              const itemProgress = typeof op.itemProgress === 'number' && Number.isFinite(op.itemProgress) ? Math.max(0, Math.min(100, op.itemProgress)) : undefined;
              return (
                <div key={op.id} className="border-b px-4 py-3 last:border-0">
                  <div className="flex items-start gap-3">
                    <div className="mt-0.5 hidden h-8 w-8 shrink-0 sm:flex items-center justify-center rounded-md bg-muted">
                      {style.icon}
                    </div>
                    <div className="min-w-0 flex-1">
                      <div className="flex min-w-0 items-start justify-between gap-3">
                        <div className="min-w-0">
                          <div className="line-clamp-2 min-w-0 break-words text-sm font-semibold text-foreground">{op.label}</div>
                          {op.detail && (
                            <div className="mt-1 [overflow-wrap:anywhere] text-xs font-medium leading-5 text-muted-foreground" title={op.detail}>{op.detail}</div>
                          )}
                          {op.phase && (
                            <div className="mt-1.5 flex flex-wrap items-center gap-2">
                              <span className={cn('inline-flex items-center rounded px-1.5 py-0.5 text-xs font-semibold', PHASE_STYLES[op.phase].className)}>
                                {PHASE_STYLES[op.phase].label}
                              </span>
                              {op.volumeSize && (
                                <span className="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground">
                                  <HardDrive size={10} />
                                  {op.volumeSize}
                                </span>
                              )}
                              {op.speed && (
                                <span className="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground">
                                  <Gauge size={10} />
                                  {op.speed}
                                </span>
                              )}
                            </div>
                          )}
                          {(op.eta || op.totalEta) && (
                            <div className="mt-1 flex flex-wrap items-center gap-2">
                              <Clock size={10} className="shrink-0 text-muted-foreground" />
                              {op.eta && (
                                <span className="text-xs font-medium text-muted-foreground">
                                  {'Volume:'} ~{op.eta}
                                </span>
                              )}
                              {op.eta && op.totalEta && (
                                <span className="text-xs text-muted-foreground/50">·</span>
                              )}
                              {op.totalEta && (
                                <span className="text-xs font-medium text-muted-foreground">
                                  {'Total:'} ~{op.totalEta}
                                </span>
                              )}
                            </div>
                          )}
                        </div>
                        <div className="flex shrink-0 flex-col items-end gap-1">
                          <span className={cn('text-xs font-medium', style.text)}>{style.label}</span>
                          <span className="text-xs font-medium text-muted-foreground">{formatElapsed(op.startedAt, op.finishedAt)}</span>
                        </div>
                      </div>
                    </div>
                    <div className="flex shrink-0 items-center gap-1">
                      {(op.logs?.length || op.error) ? (
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-9 w-9 shrink-0 rounded-md text-muted-foreground hover:text-foreground"
                          title={'Copiar detalhes'}
                          onClick={() => void navigator.clipboard?.writeText(buildCopyText(op))}
                        >
                          <Clipboard size={14} />
                        </Button>
                      ) : null}
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-9 w-9 shrink-0 rounded-md text-muted-foreground hover:text-foreground"
                        onClick={() => dismissOperation(op.id)}
                        title={op.status === 'running' ? 'Ocultar operação' : 'Remover operação'}
                      >
                        {op.status === 'running' ? <Minus size={14} /> : <X size={14} />}
                      </Button>
                    </div>
                  </div>
                  {(itemLabel || typeof op.progress === 'number') && <div className="mt-3 space-y-2 sm:pl-11">
                    {itemLabel && <div><div className="mb-1 flex justify-between gap-2 text-xs font-semibold text-muted-foreground"><span>{itemLabel}</span><span>{itemProgress === undefined ? 'Em andamento' : `${Math.round(itemProgress)}%`}</span></div>{itemProgress === undefined ? <div role="progressbar" aria-label={itemLabel} className="h-1.5 overflow-hidden rounded-full bg-muted"><div className="h-full w-1/3 animate-pulse rounded-full bg-primary/60" /></div> : <Progress aria-label={itemLabel} value={itemProgress} indicatorClassName="bg-primary/60" className="h-1.5 bg-muted" />}</div>}
                    {typeof op.progress === 'number' && <div><div className="mb-1 flex justify-between text-xs font-semibold text-muted-foreground"><span>{'Progresso total'}</span><span>{Math.round(op.progress)}%</span></div><Progress aria-label={'Progresso total'} value={op.progress} indicatorClassName={style.bar} className="h-1.5 bg-muted" /></div>}
                  </div>}
                  {op.error && (
                    <div className="mt-3 sm:ml-11 [overflow-wrap:anywhere] rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-xs leading-relaxed text-destructive">
                      {op.error}
                    </div>
                  )}
                  {visibleLogs.length ? (
                    <div className={cn(
                      'mt-3 sm:ml-11 max-h-32 overflow-auto rounded-md border px-3 py-2 font-mono',
                      isError
                        ? 'border-destructive/30 bg-destructive/5 text-destructive'
                        : 'bg-muted/50 text-muted-foreground',
                    )}>
                      {visibleLogs.map((log, index) => (
                        <div
                          key={`${op.id}-${index}-${log}`}
                          className={cn(
                            'whitespace-pre-wrap break-words text-xs leading-5',
                            isError ? 'text-destructive' : 'text-muted-foreground',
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
