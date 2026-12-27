package bandwidth

import (
	"fmt"
	"os/exec"
	"strings"

	"bindnet/worker/internal/shaping/iptables"
)

// applyGlobalMarkRules conta todo trafego ap0<->bn-uplink, sem casar
// por MAC/IP. As regras globais nao usam alvo (-j): no iptables isso
// incrementa os contadores e deixa o pacote continuar pelo chain, para
// que as regras por dispositivo tambem contem/marquem o mesmo pacote.
func applyGlobalMarkRules(apIface, uplinkIface string) error {
	if err := ensureGlobalCounterRule(apIface, uplinkIface, "bn-global-up"); err != nil {
		return fmt.Errorf("regra global de upload: %w", err)
	}
	if err := ensureGlobalCounterRule(uplinkIface, apIface, "bn-global-down"); err != nil {
		return fmt.Errorf("regra global de download: %w", err)
	}
	return nil
}

func ensureGlobalCounterRule(inIface, outIface, comment string) error {
	deleteRulesByCommentTarget(comment, "RETURN")
	if !globalCounterRuleMatches(inIface, outIface, comment) {
		iptables.DeleteByComment("mangle", shapingChain, comment)
	}
	if err := iptables.Check("-t", "mangle", "-C", shapingChain,
		"-i", inIface, "-o", outIface, "-m", "comment", "--comment", comment); err != nil {
		if err := iptables.Run("-t", "mangle", "-A", shapingChain,
			"-i", inIface, "-o", outIface, "-m", "comment", "--comment", comment); err != nil {
			return err
		}
	}
	return nil
}

func globalCounterRuleMatches(inIface, outIface, comment string) bool {
	return iptables.Check("-t", "mangle", "-C", shapingChain,
		"-i", inIface, "-o", outIface, "-m", "comment", "--comment", comment) == nil
}

func deleteRulesByCommentTarget(comment, target string) {
	output, err := exec.Command("iptables", "-w", "-t", "mangle", "-L", shapingChain, "--line-numbers", "-n").CombinedOutput()
	if err != nil {
		return
	}
	for {
		lineNumber := findRuleLineByCommentTarget(string(output), comment, target)
		if lineNumber == "" {
			return
		}
		if err := iptables.Run("-t", "mangle", "-D", shapingChain, lineNumber); err != nil {
			return
		}
		output, err = exec.Command("iptables", "-w", "-t", "mangle", "-L", shapingChain, "--line-numbers", "-n").CombinedOutput()
		if err != nil {
			return
		}
	}
}

func findRuleLineByCommentTarget(listing, comment, target string) string {
	for _, line := range strings.Split(listing, "\n") {
		if !strings.Contains(line, "/* "+comment+" */") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 1 && fields[1] == target {
			return fields[0]
		}
	}
	return ""
}
