import { useId } from "react";
import { Monitor, ScreenShare, Smartphone } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { Switch } from "@/components/ui/switch";
import { ControlLinks } from "@/components/displays/ControlLinks";
import { ControlStatusBadge } from "@/components/displays/ControlStatusBadge";
import { EndControlButton } from "@/components/displays/EndControlButton";
import { RemainingValidity } from "@/components/displays/RemainingValidity";
import { edgeLabels, modeLabel } from "@/lib/controlText";
import { edges } from "@/lib/displayLayout";
import { layoutOf, useRemoteControlMutations, type AgentStatus, type ControlLayout, type ControlNode, type Edge } from "@/lib/remoteControl";

interface ControlledNodeCardProps {
  node: ControlNode;
  agent: AgentStatus | null;
  onEdge: (edge: Edge) => void;
}

// Um nó que este computador controla: ligar, posicionar, ver o ecrã e encerrar.
export function ControlledNodeCard({ node, agent, onEdge }: ControlledNodeCardProps) {
  const id = useId();
  const { saveLayouts, view } = useRemoteControlMutations();
  const live = agent?.nodes?.[node.id];
  const devices = agent?.adbDevices ?? [];
  const Icon = node.mobile ? Smartphone : Monitor;
  const save = (patch: Partial<ControlLayout>) => saveLayouts.mutate([{ id: node.id, layout: { ...layoutOf(node), ...patch } }]);

  return (
    <article aria-labelledby={`${id}-name`} className="flex min-w-0 flex-col rounded-lg border bg-card">
      <div className="flex items-center gap-3 p-4 pb-3">
        <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
          <Icon className="h-5 w-5" />
        </div>
        <div className="min-w-0 flex-1">
          <h3 id={`${id}-name`} className="truncate font-semibold" title={node.name}>{node.name}</h3>
          <p className="truncate text-xs text-muted-foreground">{modeLabel(node.mode, node.name)}</p>
        </div>
        <Switch checked={node.enabled} onCheckedChange={(enabled) => save({ enabled })} aria-label={`Controlar ${node.name}`} />
      </div>
      <div className="flex-1 space-y-3 px-4 pb-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <ControlStatusBadge node={node} agent={agent} />
          <RemainingValidity expiresAt={node.expiresAt} />
        </div>
        {live?.problem && <p className="text-sm text-warning [overflow-wrap:anywhere]">{live.problem}</p>}
        {node.enabled && !node.side && <p className="text-xs text-muted-foreground">Escolha uma borda para o cursor passar para este ecrã.</p>}
        <ControlLinks links={live?.links} />
        <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,9rem),1fr))] gap-3">
          <div className="space-y-1.5">
            <Label htmlFor={`${id}-edge`} className="text-xs">Borda</Label>
            <SelectNative id={`${id}-edge`} value={node.side} onChange={(event) => onEdge(event.target.value as Edge)}>
              {edges.map((edge) => (
                <option key={edge} value={edge}>{edgeLabels[edge]}</option>
              ))}
            </SelectNative>
          </div>
          {node.mobile && (
            <div className="space-y-1.5">
              <Label htmlFor={`${id}-adb`} className="text-xs">Dispositivo adb</Label>
              <SelectNative id={`${id}-adb`} value={node.adbSerial} onChange={(event) => save({ adbSerial: event.target.value })}>
                <option value="">Automático</option>
                {node.adbSerial && !devices.some((device) => device.serial === node.adbSerial) && (
                  <option value={node.adbSerial}>{node.adbSerial} (não ligado)</option>
                )}
                {devices.map((device) => (
                  <option key={device.serial} value={device.serial}>{device.model ? `${device.model} (${device.serial})` : device.serial}</option>
                ))}
              </SelectNative>
            </div>
          )}
        </div>
        {node.mobile && agent && devices.length === 0 && (
          <p className="text-xs text-muted-foreground">Nenhum celular visto por adb: ligue a depuração USB no celular.</p>
        )}
        <div className="flex items-center justify-between gap-3">
          <Label htmlFor={`${id}-clipboard`} className="leading-snug">Partilhar a área de transferência</Label>
          <Switch id={`${id}-clipboard`} checked={node.clipboard} onCheckedChange={(clipboard) => save({ clipboard })} />
        </div>
      </div>
      <div className="flex flex-wrap justify-end gap-2 border-t px-4 py-3">
        {node.screen && (
          <Button size="sm" variant="outline" title={agent ? undefined : "Abra o programa Bindnet para ver o ecrã"} disabled={!agent || view.isPending} onClick={() => view.mutate(node.id)}>
            <ScreenShare className="h-4 w-4" />
            Ver ecrã
          </Button>
        )}
        <EndControlButton node={node} />
      </div>
    </article>
  );
}
