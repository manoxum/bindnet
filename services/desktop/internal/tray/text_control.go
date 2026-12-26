package tray

import "bindnet/desktop/internal/bindnet"

// controllable são os nós com acordo em vigor em que este computador manda.
func controllable(nodes []bindnet.ControlNode) []bindnet.ControlNode {
	found := []bindnet.ControlNode{}
	for _, node := range nodes {
		if node.State == "active" && node.Mode != "receive" {
			found = append(found, node)
		}
	}
	return found
}
