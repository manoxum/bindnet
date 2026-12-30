# Interruptor da depuração do celular (adb) — plano, sem código

## O que faz
- Liga/desliga `Settings.Global.ADB_ENABLED` no celular. `WRITE_SECURE_SETTINGS` dado uma vez:
  `adb shell pm grant com.bindnet.node android.permission.WRITE_SECURE_SETTINGS`. Só a depuração por USB/adb_enabled;
  a depuração sem fios (`adb_wifi_enabled`) não se liga.
- No celular: ligar/desligar direto. Do computador: LIGAR pede Aceitar/Recusar no celular; DESLIGAR é imediato.
- Condições para o computador: par emparelhado, acordo de controle ativo no sentido computador→celular (não `view_only`),
  interruptor novo «Deixar o computador pedir a depuração» (desligado por omissão, por computador) e permissão concedida.
  Para LIGAR, ainda a entrada aberta (`entrance.open`, PIN do Bindnet). Sem ecrã de controle novo: sem isso, nada muda.

## Protocolo (canal cifrado existente, sessão de controle)
- `HELLO` do celular: campo opcional `adb`: `"on"`/`"off"`; ausente = não sabe, sem permissão ou não deixa. É o estado.
- Moldura `DEBUG_SET = 74` (computador→celular), JSON `{"id":u64,"on":bool}`. Só enviada a quem anunciou `adb`.
- Moldura `DEBUG_ANSWER = 75` (celular→computador), `{"id","result":"done|asking|refused|expired|unavailable"}`.
- Ids repetidos ignoram-se (reenvio na troca de canal); o pedido expira em 30 s; um só pendente; após recusa, 60 s de espera.
- Compatibilidade: tudo aditivo; `MIN_COMPATIBLE` fica em `v1.0.1.0` (registar no histórico de compatibility.md e CHANGELOG).

## App (services/bindnet-android/app/src/main, salvo indicação)
- `AndroidManifest.xml`: `WRITE_SECURE_SETTINGS` (`tools:ignore="ProtectedPermissions"`); activity `.share.debug.DebugAskActivity` não exportada.
- Novo `share/debug/DebugSwitch.kt`: `state()`, `set(on)` (putInt, lê de volta), `ContentObserver` só com o serviço vivo → `host.poke()`.
- Novo `share/debug/DebugAskActivity.kt`: Aceitar/Recusar com componentes existentes; exige ecrã desbloqueado e credencial do
  celular (`createConfirmDeviceCredentialIntent`), `filterTouchesWhenObscured`, `setHideOverlayWindows`; fecha aos 30 s.
- `share/ShareNotice.kt:36` (`ask`) como molde: notificação nova SEM botões Aceitar/Recusar, só abre a activity.
- `share/PhoneHost.kt:61` (`take`): ramo `Frame.DEBUG_SET`; `:50` `grant()`; desligar vale como `LEAVE` (sem exigir entrada).
- `share/ShareSettings.kt` (`follow`, `off`, `save`) e `core/.../phone/ShareGate.kt:9,12,25`: `debug` em switches e grant
  (não depende de acessibilidade). `share/ShareWatch.kt:52`: `debug` também mantém o serviço vivo.
- `share/ShareGreeting.kt:15-28` e `core/.../control/Greeting.kt:29`: campo `adb`. `core/.../control/Frames.kt:~70`: 74 e 75.
- `ui/control/share/SharePanel.kt:65`: dois `FileSwitch` («Depuração do celular (adb)» e «Deixar o computador pedir a depuração»),
  visíveis com o primeiro desativado e texto do comando quando falta a permissão. Sem mudar design nem animações.

## Agente Rust (services/bindnet-remote/src)
- `wire/frames.rs:58`: `DEBUG_SET`, `DEBUG_ANSWER`. `wire/messages.rs:33`: `adb: String` (`default`) no `Greeting`.
- `ipc/mod.rs:108-145` (`Node`): `debug_ask: {at: u64, on: bool}` opcional.
- `ipc/tell.rs:87-125` (`NodeStatus`): `debug: Option<{on, state}>`; `hub/status.rs:99,156` preenche-o só se `adb` anunciado.
- Novo `hub/debug.rs`: envia se `is_mine_to_control()`, `adb` anunciado e `at` maior; guarda o resultado.
- `hub/mod.rs:148-152`: comparar `debug_ask.at` com o anterior (nó novo não age: não repete um «ligar» após reinício).
- `hub/guest.rs:36`: `DEBUG_ANSWER` só de nó que controlo, só com id pendente, resultado de lista fechada.

## Backend e programa Go
- `bindnet-backend/internal/remotecontrol`: novo `debug.go` com `PUT /api/remote-control/nodes/{id}/debug {"on":bool}`
  (`RequireSession`, auditoria sem segredos); registar em `routes.go:~86`. Mapa em `service.go:55`; campo `debugAsk` em
  `agent_node.go:29` preenchido em `agent.go:~57`, omitido após 30 s; `at` em milissegundos (sobrevive a reinício do backend). `wake()` entrega já.
- `bindnet-desktop`: nada a mudar — nós e estado passam crus (`internal/remote/config.go` `parse`/`config`/`takeStatus`). Confirmar com teste.

## Painel (services/bindnet-frontend/src)
- `lib/displays/types.ts` (`AgentNodeStatus`): `debug?: {on, state}`. `lib/displays/remoteControl.ts`: mutação `setDebug`.
- Novo `components/phone/DebugSwitch.tsx` (componentes existentes); `pages/mesh/Phone.tsx:8-40`: cartão por celular com `debug`,
  acima dos avisos (o retorno «Sem avisos» não o pode esconder). Estados: ligado, desligado, à espera, recusado.

## SoT
`docs/SoT/remote-control.md` (§Celular pelo app: regra, molduras 74/75), `security.md`, `mobile.md`, `compatibility.md`.

## Ensaios
- Kotlin (`core/src/test`): `shareGrant` com `debug`; regra de aceitação (expirado, repetido, view_only, entrada fechada); JSON do Greeting.
- Rust (`hub/tests/`): não envia a quem não anuncia; não age em nó novo; recusa resposta de quem não controlo; HELLO antigo.
- Go: rota sem sessão = 401; `debugAsk` expira; repasse cru no desktop. `tsc` no frontend.
- No TCL (depois de autorizado): ligar/recusar/expirar; desligar; app antigo e computador antigo; medir latência de gestos antes e depois;
  consumo em repouso; tentar aceitar pelo controle remoto (tem de falhar).

## Riscos e decisões
- O computador tocar no «Aceitar»: a `WindowGuard` protege o próprio Bindnet, mas um aviso flutuante é do sistema — por isso
  sem botões nele, com credencial do celular e gestos remotos recusados enquanto há pedido.
- `WRITE_SECURE_SETTINGS` é larga (permite, p. ex., ativar acessibilidade): usar só em `DebugSwitch`; `pm revoke` desfaz.
- Desligar corta o adb que houver: controlo pelo cabo (passa ao app), depuração sem fios e a instalação/ensaios por adb.
  Voltar a ligar não repõe o sem fios. As chaves adb já autorizadas continuam: ligar dá acesso a todos esses computadores.
- Sem canal (app fechado e `PhoneShareService` parado) o computador não chega ao celular: o painel mostra indisponível.
- Há fabricantes que pedem outra opção para o `pm grant`, ou repõem o valor; a permissão perde-se ao desinstalar.
- A decidir: permitir LIGAR também pela internet direta? (o plano permite, porque exige confirmação no celular).
- A confirmar ao implementar: fila de 74/75 como controle, não como volume (`SendQueue.kt:36` e `link/queue`).
