import React, { createContext, useCallback, useContext, useMemo, useState } from 'react';

export type OperationStatus = 'running' | 'success' | 'error';

export interface OperationItem {
  id: string;
  stackId?: string;
  hidden?: boolean;
  label: string;
  status: OperationStatus;
  progress?: number;
  detail?: string;
  logs?: string[];
  error?: string;
  startedAt: number;
  finishedAt?: number;
  phase?: 'preparing' | 'transferring' | 'finalizing' | 'done';
  speed?: string;
  volumeSize?: string;
  volumeIndex?: number;
  volumeTotal?: number;
  itemProgress?: number;
  itemLabel?: string;
  cancelable?: boolean;
  cancelStackId?: string;
  eta?: string;
  totalEta?: string;
}

interface OperationsContextValue {
  operations: OperationItem[];
  addOperation: (label: string, stackId?: string) => string;
  panelOpenVersion: number;
  /** Mostra e expande o painel (ex.: ao iniciar uma tarefa). */
  showOperations: () => void;
  updateOperation: (id: string, data: Pick<OperationItem, 'progress' | 'detail' | 'itemProgress' | 'itemLabel'> & { appendLog?: string; stackId?: string }) => void;
  finishOperation: (id: string, status: Exclude<OperationStatus, 'running'>, error?: string) => void;
  dismissOperation: (id: string) => void;
  clearFinished: () => void;
  runOperation: <T>(label: string, task: () => Promise<T>) => Promise<T>;
}

const OperationsContext = createContext<OperationsContextValue | null>(null);

const MAX_OPERATIONS = 12;

export function OperationsProvider({ children }: { children: React.ReactNode }) {
  const [operations, setOperations] = useState<OperationItem[]>([]);
  const [panelOpenVersion, setPanelOpenVersion] = useState(0);

  React.useEffect(() => {
    const handleLongOperation = (event: Event) => {
      const detail = (event as CustomEvent<{
        operationId?: string;
        label?: string;
        status?: OperationStatus;
        progress?: number;
        detail?: string;
        error?: string;
        logs?: string[];
        phase?: 'preparing' | 'transferring' | 'finalizing' | 'done';
        speed?: string;
        volumeSize?: string;
        volumeIndex?: number;
        volumeTotal?: number;
        itemProgress?: number;
        itemLabel?: string;
        cancelable?: boolean;
        cancelStackId?: string;
        eta?: string;
        totalEta?: string;
      }>).detail;

      if (!detail?.operationId || !detail.label || !detail.status) {
        return;
      }
      const { operationId, label, status } = detail;

      setOperations((current) => {
        const existing = current.find((item) => item.id === operationId);
        if (existing && existing.status !== "running" && status === 'running') {
          return current;
        }
        if (existing && existing.status === 'running' && status === 'running'
          && detail.progress !== undefined && existing.progress !== undefined && detail.progress < existing.progress) {
          return current;
        }

        const logs = detail.logs?.length ? detail.logs.slice(-8) : existing?.logs;
        const nextItem: OperationItem = {
          id: operationId,
          label,
          stackId: detail.cancelStackId ?? existing?.stackId,
          hidden: status === 'error' ? false : existing?.hidden,
          status,
          progress: detail.progress ?? existing?.progress ?? 0,
          detail: detail.detail ?? existing?.detail,
          logs,
          error: detail.error,
          startedAt: existing?.startedAt ?? Date.now(),
          finishedAt: status === 'running' ? undefined : (existing?.finishedAt ?? Date.now()),
          phase: detail.phase ?? (status === 'running' ? existing?.phase : undefined),
          speed: detail.speed,
          volumeSize: detail.volumeSize,
          volumeIndex: detail.volumeIndex,
          volumeTotal: detail.volumeTotal,
          itemProgress: detail.itemProgress,
          itemLabel: detail.itemLabel,
          cancelable: detail.cancelable,
          cancelStackId: detail.cancelStackId,
          eta: detail.eta,
          totalEta: detail.totalEta,
        };

        if (existing) {
          return current.map((item) => item.id === operationId ? nextItem : item);
        }

        return [nextItem, ...current].filter((item, index) => index < MAX_OPERATIONS || item.status === 'running');
      });
    };

    window.addEventListener('long-operation', handleLongOperation);
    return () => window.removeEventListener('long-operation', handleLongOperation);
  }, []);

  const addOperation = useCallback((label: string, stackId?: string): string => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2)}`;
    setOperations((current) => [
      { id, label, stackId, status: 'running' as const, progress: 0, logs: [], startedAt: Date.now() },
      ...current,
    ].filter((item, index) => index < MAX_OPERATIONS || item.status === 'running'));
    return id;
  }, []);

  const updateOperation = useCallback((id: string, data: Pick<OperationItem, 'progress' | 'detail' | 'itemProgress' | 'itemLabel'> & { appendLog?: string; stackId?: string }) => {
    setOperations((current) =>
      current.map((item) => {
        if (item.id !== id) return item;
        const nextLogs = data.appendLog ? [...(item.logs ?? []), data.appendLog].slice(-8) : item.logs;
        return {
          ...item,
          ...(data.progress !== undefined ? { progress: Math.max(0, Math.min(100, data.progress)) } : {}),
          ...(data.detail !== undefined ? { detail: data.detail } : {}),
          ...(data.stackId !== undefined ? { stackId: data.stackId } : {}),
          ...('itemProgress' in data ? { itemProgress: data.itemProgress } : {}),
          ...('itemLabel' in data ? { itemLabel: data.itemLabel } : {}),
          ...(nextLogs !== undefined ? { logs: nextLogs } : {}),
        };
      }),
    );
  }, []);

  const finishOperation = useCallback((id: string, status: Exclude<OperationStatus, 'running'>, error?: string) => {
    setOperations((current) =>
      current.map((item) =>
        item.id === id ? { ...item, hidden: status === 'error' ? false : item.hidden, status, progress: status === 'success' ? 100 : item.progress, error, finishedAt: Date.now() } : item,
      ),
    );
  }, []);

  const dismissOperation = useCallback((id: string) => {
    setOperations((current) => current.flatMap((item) => item.id !== id ? [item] : item.status === 'running' ? [{ ...item, hidden: true }] : []));
  }, []);

  const showOperations = useCallback(() => {
    setOperations((current) => current.map((item) => ({ ...item, hidden: false })));
    setPanelOpenVersion((value) => value + 1);
  }, []);

  const clearFinished = useCallback(() => {
    setOperations((current) => current.filter((item) => item.status === 'running'));
  }, []);

  const runOperation = useCallback(async <T,>(label: string, task: () => Promise<T>): Promise<T> => {
    const id = addOperation(label);
    try {
      const result = await task();
      finishOperation(id, 'success');
      return result;
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Operação falhou.';
      finishOperation(id, 'error', message);
      throw error;
    }
  }, [addOperation, finishOperation]);

  const value = useMemo(() => ({
    operations,
    panelOpenVersion,
    showOperations,
    addOperation,
    updateOperation,
    finishOperation,
    dismissOperation,
    clearFinished,
    runOperation,
  }), [operations, panelOpenVersion, showOperations, addOperation, updateOperation, finishOperation, dismissOperation, clearFinished, runOperation]);

  return <OperationsContext.Provider value={value}>{children}</OperationsContext.Provider>;
}

export function useOperations(): OperationsContextValue {
  const ctx = useContext(OperationsContext);
  if (!ctx) {
    throw new Error('useOperations must be used within an OperationsProvider');
  }
  return ctx;
}
