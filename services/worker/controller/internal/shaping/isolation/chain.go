package isolation

import (
	"os/exec"
	"strings"

	"bindnet/worker/internal/shaping/interfaces"
	"bindnet/worker/internal/shaping/iptables"
)

// syncIsolationChain materializa o estado desejado do chain. Como a
// ordem das entradas importa (o firewall casa a primeira), o chain e
// reconstruido por inteiro quando a assinatura muda; quando ja bate,
// e um no-op (so uma leitura) - o caso comum a cada ciclo de
// reconciliacao.
func syncIsolationChain(apIface string, pairs []isolationPairPayload) error {
	_ = iptables.Run("-N", isolationChain)
	if err := ensureIsolationJump(apIface); err != nil {
		return err
	}

	desired := desiredIsolationComments(pairs)
	if iptables.EqualStringSlices(currentIsolationComments(), desired) {
		return nil
	}

	if err := iptables.Run("-F", isolationChain); err != nil {
		return err
	}
	if err := iptables.Run(
		"-A", isolationChain,
		"-m", "conntrack", "--ctstate", "RELATED,ESTABLISHED",
		"-m", "comment", "--comment", isolationEstablishedComment, "-j", "ACCEPT",
	); err != nil {
		return err
	}
	for index, pair := range pairs {
		if err := iptables.Run(isolationEntryArgs(index, pair)...); err != nil {
			return err
		}
	}
	return iptables.Run(
		"-A", isolationChain,
		"-m", "comment", "--comment", isolationDropComment, "-j", "DROP",
	)
}

// currentIsolationComments le os comentarios das regras do chain, em
// ordem - a assinatura atual para comparar com a desejada.
func currentIsolationComments() []string {
	output, err := exec.Command("iptables", "-w", "-S", isolationChain).CombinedOutput()
	if err != nil {
		return nil
	}
	var comments []string
	for _, line := range strings.Split(string(output), "\n") {
		if idx := strings.Index(line, "--comment "); idx >= 0 {
			comments = append(comments, iptables.ParseComment(line[idx+len("--comment "):]))
		}
	}
	return comments
}

// ensureIsolationJump garante o unico ponto de entrada do chain: um
// jump em FORWARD restrito ao hairpin da interface AP atual. Se a
// interface mudou (ap0 virtual vs placa fisica, conforme o modo do
// create_ap), remove o jump antigo pelo comentario antes de inserir o
// novo - nunca ficam dois jumps validos ao mesmo tempo.
func ensureIsolationJump(apIface string) error {
	if iptables.Check(
		"-C", "FORWARD",
		"-i", apIface, "-o", apIface,
		"-m", "comment", "--comment", isolationJumpComment, "-j", isolationChain,
	) == nil {
		return nil
	}
	iptables.DeleteByComment("", "FORWARD", isolationJumpComment)
	return iptables.Run(
		"-I", "FORWARD", "1",
		"-i", apIface, "-o", apIface,
		"-m", "comment", "--comment", isolationJumpComment, "-j", isolationChain,
	)
}

// teardownIsolation desmonta o isolamento por completo (interruptor
// desligado ou hotspot parado): remove o jump de FORWARD, apaga o
// chain e reverte os sysctls de hairpin. Best-effort de proposito -
// com o hotspot ja parado a interface AP pode nem existir mais (os
// sysctls dela morrem junto), e nada aqui deve falhar o desligamento.
func teardownIsolation(ifaceParam string) {
	iptables.DeleteByComment("", "FORWARD", isolationJumpComment)
	_ = iptables.Run("-F", isolationChain)
	_ = iptables.Run("-X", isolationChain)
	if ifaceParam == "" {
		return
	}
	if apIface, _, err := interfaces.Resolve(ifaceParam); err == nil {
		revertIsolationSysctls(apIface)
	}
}
