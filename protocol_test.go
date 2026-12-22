package main

import "testing"

func TestEncodeAndParseNoiseControl(t *testing.T) {
	pkt := EncodeSetNoiseControl(ModeANC)
	if pkt[0] != SomByte || pkt[len(pkt)-1] != EomByte {
		t.Fatalf("invalid framing: %x", pkt)
	}
	if pkt[3] != MsgIDNoiseControls || pkt[4] != byte(ModeANC) {
		t.Fatalf("unexpected msgID/payload: %x", pkt)
	}

	var parser StreamParser
	// Feed with garbage prefix and split across chunks
	stream := append([]byte{0x00, 0x11}, pkt...)
	got := parser.Feed(stream[:5])
	if len(got) != 0 {
		t.Fatalf("expected 0 packets on partial feed, got %d", len(got))
	}
	got = parser.Feed(stream[5:])
	if len(got) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(got))
	}
	if got[0].MsgID != MsgIDNoiseControls || len(got[0].Payload) != 1 || got[0].Payload[0] != byte(ModeANC) {
		t.Fatalf("unexpected decoded packet: %+v", got[0])
	}
}

func TestParseExtendedStatusAndUpdate(t *testing.T) {
	updatePkt := EncodeSppRequest(MsgIDNoiseControlsUpdate, []byte{byte(ModeAdaptive)})
	var parser StreamParser
	pkts := parser.Feed(updatePkt)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	mode, err := ParseNoiseControlFromPacket(pkts[0])
	if err != nil || mode != ModeAdaptive {
		t.Fatalf("expected ModeAdaptive, got %v (err=%v)", mode, err)
	}

	extPayload := make([]byte, 20)
	extPayload[12] = byte(ModeAmbient)
	extPkt := EncodeSppRequest(MsgIDExtendedStatusUpdated, extPayload)
	pkts = parser.Feed(extPkt)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	mode, err = ParseNoiseControlFromPacket(pkts[0])
	if err != nil || mode != ModeAmbient {
		t.Fatalf("expected ModeAmbient, got %v (err=%v)", mode, err)
	}
}
