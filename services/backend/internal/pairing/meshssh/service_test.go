package meshssh

import (
	"testing"
)

func TestDecideSSHWithoutWaiter(t *testing.T) {
	s := &SSH{}
	if err := s.DecideSSH(1, true); err == nil {
		t.Error("decidir um pedido inexistente devia falhar")
	}
	ch := s.sshWaiter(7)
	if err := s.DecideSSH(7, false); err != nil {
		t.Fatal(err)
	}
	if <-ch {
		t.Error("a decisao devia ser negar")
	}
	if err := s.DecideSSH(7, true); err == nil {
		t.Error("segunda decisao devia falhar")
	}
}
