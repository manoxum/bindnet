package routing

import (
	"fmt"
	"strings"
	"testing"
)

func TestEveryConcurrentSlotHasAnExclusiveTableAndFailClosedRule(t *testing.T) {
	rules := Firewall()
	for index := range Slots {
		config := Config{Device: fmt.Sprintf("tun%d", index), Mark: uint32(BaseMark + index)}
		if err := config.Validate(); err != nil {
			t.Fatal(err)
		}
		commands := config.commands()
		if commands[0][4] != fmt.Sprint(config.Mark) || commands[0][7] != config.Device ||
			commands[1][len(commands[1])-1] != "prohibit" || commands[2][len(commands[2])-1] != fmt.Sprint(config.Mark) {
			t.Fatalf("slot %d can use another table or main fallback: %v", index, commands)
		}
		if !strings.Contains(rules, fmt.Sprintf("meta mark 0x%x oifname != %q reject", config.Mark, config.Device)) {
			t.Fatal("slot lacks a device-specific kill switch", config)
		}
	}
	for _, config := range []Config{{"tun0", BaseMark + 1}, {"tun8", BaseMark + 8}, {"eth0", BaseMark}} {
		if config.Validate() == nil {
			t.Fatal("cross-slot routing configuration accepted", config)
		}
	}
}
