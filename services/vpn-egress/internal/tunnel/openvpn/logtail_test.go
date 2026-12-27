package openvpn

import "testing"

func TestLogTailKeepsLastUsefulLineWithoutTimestamp(t *testing.T) {
	var tail logTail
	_, _ = tail.Write([]byte("2026-12-22 22:02:11 us=432991 SENT CONTROL [x]: 'PUSH_REQUEST'\n2026-12-22 22:02:13 us=230351 AUTH: Received control message: AUTH_FAILED\n\n"))
	if got := tail.reason(); got != "AUTH: Received control message: AUTH_FAILED" {
		t.Fatalf("%q", got)
	}
	for i := 0; i < 500; i++ {
		_, _ = tail.Write([]byte("linha longa de teste para encher o buffer\n"))
	}
	if len(tail.buf) > logTailMax {
		t.Fatal("o buffer nao pode crescer sem limite")
	}
}

func TestReasonSkipsGenericFatalError(t *testing.T) {
	tail := &logTail{}
	tail.Write([]byte("2026-12-22 22:50:01 TLS Error: TLS key negotiation failed to occur within 60 seconds\n2026-12-22 22:50:01 Exiting due to fatal error\n"))
	if got := tail.reason(); got != "TLS Error: TLS key negotiation failed to occur within 60 seconds" {
		t.Fatalf("reason = %q", got)
	}
	only := &logTail{}
	only.Write([]byte("Exiting due to fatal error\n"))
	if got := only.reason(); got != "Exiting due to fatal error" {
		t.Fatalf("reason = %q", got)
	}
}
