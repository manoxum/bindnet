import { MonitorUp, ScreenShare } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { SelectNative } from "@/components/ui/select-native";
import { Switch } from "@/components/ui/switch";
import { ControlLinks } from "@/components/displays/ControlLinks";
import { EndControlButton } from "@/components/displays/EndControlButton";
import { PointerSpeedSelect } from "@/components/displays/PointerSpeedSelect";
import { RemainingValidity } from "@/components/displays/RemainingValidity";
import { slotStatus } from "@/components/displays/grid/GridCell";
import type { Slot } from "@/lib/displayGrid";
import { layoutOf, useRemoteControlMutations, type AgentStatus, type ControlLayout, type SessionKind } from "@/lib/remoteControl";

// O que se ajusta num nó já colocado: ligar, ver ou projetar, encerrar e retirar.
export function SlotDetails({ slot, agent, onRemove }: { slot: Slot; agent: AgentStatus | null; onRemove: () => void }) {
  const node = slot.node!;
  const kind = slot.kind as SessionKind;
  const { saveLayouts, view } = useRemoteControlMutations(kind);
  const live = agent?.nodes?.[node.id];
  const devices = agent?.adbDevices ?? [];
  const save = (patch: Partial<ControlLayout>) => saveLayouts.mutate([{ id: node.id, layout: { ...layoutOf(node), ...patch } }]);
  const active = node.state === "active";

  return (
    <div className="space-y-3 rounded-lg border p-3">
      <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
        <span>{slotStatus(slot, agent).text}</span>
        {active && <RemainingValidity expiresAt={node.expiresAt} />}
      </div>
      {live?.problem && <p className="text-sm text-warning [overflow-wrap:anywhere]">{live.problem}</p>}
      {active && kind === "control" && (
        <>
          <div className="flex items-center justify-between gap-3">
            <Label htmlFor="slot-enabled">Controle ligado</Label>
            <Switch id="slot-enabled" checked={node.enabled} onCheckedChange={(enabled) => save({ enabled })} />
          </div>
          <div className="flex items-center justify-between gap-3">
            <Label htmlFor="slot-clipboard">Partilhar a área de transferência</Label>
            <Switch id="slot-clipboard" checked={node.clipboard} onCheckedChange={(clipboard) => save({ clipboard })} />
          </div>
          {node.mobile && (
            <div className="space-y-1.5">
              <Label htmlFor="slot-adb" className="text-xs">Dispositivo adb</Label>
              <SelectNative id="slot-adb" value={node.adbSerial} onChange={(event) => save({ adbSerial: event.target.value })}>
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
          <PointerSpeedSelect id="slot-speed" node={node} onChange={(pointerSpeed) => save({ pointerSpeed })} />
          <ControlLinks links={live?.links} />
        </>
      )}
      <div className="flex flex-wrap justify-end gap-2">
        <Button size="sm" variant="ghost" onClick={onRemove}>Retirar da célula</Button>
        {active && <EndControlButton node={node} kind={kind} label="Encerrar sessão" />}
        {active && (kind === "display" || node.screen) && (
          <Button size="sm" variant="outline" disabled={!agent || view.isPending} onClick={() => view.mutate(node.id)}>
            {kind === "display" ? <MonitorUp className="h-4 w-4" /> : <ScreenShare className="h-4 w-4" />}
            {kind === "display" ? "Projetar" : "Ver ecrã"}
          </Button>
        )}
      </div>
    </div>
  );
}
