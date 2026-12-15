package iso8583

import (
	"testing"
)

func TestPackUnpackRoundTrip(t *testing.T) {
	orig := NewMessage("0100")
	orig.Fields[2] = "4543601234567890"
	orig.Fields[3] = "000000"
	orig.Fields[4] = "000000025000" // 250.00 TRY
	orig.Fields[7] = "1215153000"
	orig.Fields[11] = "000042"
	orig.Fields[41] = "POS00001"
	orig.Fields[49] = "949"

	raw, err := orig.Pack()
	if err != nil {
		t.Fatalf("Pack failed: %v", err)
	}

	parsed, err := Unpack(raw)
	if err != nil {
		t.Fatalf("Unpack failed: %v", err)
	}
	if parsed.MTI != orig.MTI {
		t.Fatalf("MTI mismatch: got %s want %s", parsed.MTI, orig.MTI)
	}
	for de, want := range orig.Fields {
		if got := parsed.Fields[de]; got != want {
			t.Fatalf("DE%d mismatch: got %q want %q", de, got, want)
		}
	}
}

func TestTCPAuthorizationAndReversalFlow(t *testing.T) {
	const testPAN = "4543601234567890"
	srv := NewSwitchServer(map[string]int64{
		testPAN: 100_000, // 1,000.00 TRY
	})
	addr, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatalf("server start failed: %v", err)
	}
	defer srv.Close()

	// 1. Network Echo Test (0800 -> 0810)
	echo := NewMessage("0800")
	echo.Fields[7] = "1215153000"
	echo.Fields[11] = "000001"
	echoResp, err := SendTCP(addr, echo)
	if err != nil || echoResp.MTI != "0810" || echoResp.Fields[39] != "00" {
		t.Fatalf("echo failed: resp=%+v err=%v", echoResp, err)
	}

	// 2. Valid Authorization 250.00 TRY (0100 -> 0110, DE39=00)
	auth := NewMessage("0100")
	auth.Fields[2] = testPAN
	auth.Fields[3] = "000000"
	auth.Fields[4] = "000000025000"
	auth.Fields[7] = "1215153005"
	auth.Fields[11] = "000002"
	auth.Fields[41] = "POS00001"
	auth.Fields[49] = "949"

	authResp, err := SendTCP(addr, auth)
	if err != nil {
		t.Fatalf("auth TCP failed: %v", err)
	}
	if authResp.MTI != "0110" || authResp.Fields[39] != "00" || authResp.Fields[38] == "" {
		t.Fatalf("expected approved 0110 with DE38, got %+v", authResp)
	}
	if bal := srv.CardBalance(testPAN); bal != 75_000 {
		t.Fatalf("expected balance 75000, got %d", bal)
	}

	// 3. Insufficient Funds 99,999.00 TRY (0100 -> 0110, DE39=51)
	overLimit := NewMessage("0100")
	overLimit.Fields[2] = testPAN
	overLimit.Fields[3] = "000000"
	overLimit.Fields[4] = "000009999900"
	overLimit.Fields[7] = "1215153010"
	overLimit.Fields[11] = "000003"
	overLimit.Fields[41] = "POS00001"
	overLimit.Fields[49] = "949"

	overResp, err := SendTCP(addr, overLimit)
	if err != nil || overResp.Fields[39] != "51" {
		t.Fatalf("expected DE39=51 (insufficient funds), got %+v err=%v", overResp, err)
	}

	// 4. Unknown Card (DE39=14)
	unknown := NewMessage("0100")
	unknown.Fields[2] = "5555444433332222"
	unknown.Fields[3] = "000000"
	unknown.Fields[4] = "000000001000"
	unknown.Fields[11] = "000004"
	unknownResp, err := SendTCP(addr, unknown)
	if err != nil || unknownResp.Fields[39] != "14" {
		t.Fatalf("expected DE39=14 (invalid card), got %+v err=%v", unknownResp, err)
	}

	// 5. Reversal of the 250.00 TRY purchase (0400 -> 0410, balance restored to 100,000)
	rev := NewMessage("0400")
	rev.Fields[2] = testPAN
	rev.Fields[3] = "000000"
	rev.Fields[4] = "000000025000"
	rev.Fields[11] = "000002"
	revResp, err := SendTCP(addr, rev)
	if err != nil || revResp.MTI != "0410" || revResp.Fields[39] != "00" {
		t.Fatalf("reversal failed: %+v err=%v", revResp, err)
	}
	if bal := srv.CardBalance(testPAN); bal != 100_000 {
		t.Fatalf("expected balance restored to 100000, got %d", bal)
	}
}
