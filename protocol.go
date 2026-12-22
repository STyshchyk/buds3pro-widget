package main

import (
	"encoding/binary"
	"errors"
)

// NoiseControlMode matches Samsung Galaxy Buds3 Pro NoiseControlModes enum.
type NoiseControlMode byte

const (
	ModeOff      NoiseControlMode = 0 // Вимкнено
	ModeANC      NoiseControlMode = 1 // Активне шумопоглинання
	ModeAmbient  NoiseControlMode = 2 // Звуковий фон
	ModeAdaptive NoiseControlMode = 3 // Адаптивний
	ModeUnknown  NoiseControlMode = 255
)

const (
	SomByte byte = 0xFD
	EomByte byte = 0xDD

	MsgIDExtendedStatusUpdated byte = 97  // 0x61
	MsgIDNoiseControlsUpdate   byte = 119 // 0x77
	MsgIDNoiseControls         byte = 120 // 0x78
)

// crc16Tab is the exact CRC16-CCITT lookup table used by Samsung Galaxy Buds SPP.
var crc16Tab = [256]uint16{
	0, 4129, 8258, 12387, 16516, 20645, 24774, 28903, 33032, 37161, 41290,
	45419, 49548, 53677, 57806, 61935, 4657, 528, 12915, 8786, 21173, 17044, 29431, 25302,
	37689, 33560, 45947, 41818, 54205, 50076, 62463, 58334, 9314, 13379, 1056, 5121, 25830,
	29895, 17572, 21637, 42346, 46411, 34088, 38153, 58862, 62927, 50604, 54669, 13907,
	9842, 5649, 1584, 30423, 26358, 22165, 18100, 46939, 42874, 38681, 34616, 63455, 59390,
	55197, 51132, 18628, 22757, 26758, 30887, 2112, 6241, 10242, 14371, 51660, 55789,
	59790, 63919, 35144, 39273, 43274, 47403, 23285, 19156, 31415, 27286, 6769, 2640,
	14899, 10770, 56317, 52188, 64447, 60318, 39801, 35672, 47931, 43802, 27814, 31879,
	19684, 23749, 11298, 15363, 3168, 7233, 60846, 64911, 52716, 56781, 44330, 48395,
	36200, 40265, 32407, 28342, 24277, 20212, 15891, 11826, 7761, 3696, 65439, 61374,
	57309, 53244, 48923, 44858, 40793, 36728, 37256, 33193, 45514, 41451, 53516, 49453,
	61774, 57711, 4224, 161, 12482, 8419, 20484, 16421, 28742, 24679, 33721, 37784, 41979,
	46042, 49981, 54044, 58239, 62302, 689, 4752, 8947, 13010, 16949, 21012, 25207, 29270,
	46570, 42443, 38312, 34185, 62830, 58703, 54572, 50445, 13538, 9411, 5280, 1153, 29798,
	25671, 21540, 17413, 42971, 47098, 34713, 38840, 59231, 63358, 50973, 55100, 9939,
	14066, 1681, 5808, 26199, 30326, 17941, 22068, 55628, 51565, 63758, 59695, 39368,
	35305, 47498, 43435, 22596, 18533, 30726, 26663, 6336, 2273, 14466, 10403, 52093,
	56156, 60223, 64286, 35833, 39896, 43963, 48026, 19061, 23124, 27191, 31254, 2801,
	6864, 10931, 14994, 64814, 60687, 56684, 52557, 48554, 44427, 40424, 36297, 31782,
	27655, 23652, 19525, 15522, 11395, 7392, 3265, 61215, 65342, 53085, 57212, 44955,
	49082, 36825, 40952, 28183, 32310, 20053, 24180, 11923, 16050, 3793, 7920,
}

func crc16CCITT(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc = crc16Tab[((crc>>8)^uint16(b))&0xFF] ^ (crc << 8)
	}
	return crc
}

// EncodeSppRequest encodes a Samsung Galaxy Buds3 Pro SPP Request packet.
func EncodeSppRequest(msgID byte, payload []byte) []byte {
	size := uint16(1 + len(payload) + 2) // MsgID + Payload + CRC16
	pkt := make([]byte, 1+2+int(size)+1) // SOM + Header(2) + Body(size) + EOM

	pkt[0] = SomByte
	binary.LittleEndian.PutUint16(pkt[1:3], size)
	pkt[3] = msgID
	copy(pkt[4:4+len(payload)], payload)

	crc := crc16CCITT(pkt[3 : 4+len(payload)])
	binary.LittleEndian.PutUint16(pkt[4+len(payload):6+len(payload)], crc)
	pkt[6+len(payload)] = EomByte
	return pkt
}

// EncodeSetNoiseControl builds the exact packet to switch noise control mode.
func EncodeSetNoiseControl(mode NoiseControlMode) []byte {
	return EncodeSppRequest(MsgIDNoiseControls, []byte{byte(mode)})
}

// SppPacket represents a decoded incoming SPP message.
type SppPacket struct {
	MsgID   byte
	Payload []byte
}

// StreamParser incrementally extracts valid SPP packets from an RFCOMM byte stream.
type StreamParser struct {
	buf []byte
}

// Feed appends raw bytes and returns any complete, valid packets found.
func (p *StreamParser) Feed(data []byte) []SppPacket {
	p.buf = append(p.buf, data...)
	var out []SppPacket

	for {
		// Find SOM byte (0xFD)
		somIdx := -1
		for i, b := range p.buf {
			if b == SomByte {
				somIdx = i
				break
			}
		}
		if somIdx == -1 {
			p.buf = p.buf[:0]
			break
		}
		if somIdx > 0 {
			p.buf = p.buf[somIdx:]
		}
		if len(p.buf) < 7 {
			// Minimum packet: SOM(1) + Header(2) + MsgID(1) + CRC(2) + EOM(1) = 7
			break
		}

		header := binary.LittleEndian.Uint16(p.buf[1:3])
		size := int(header & 0x03FF) // lower 10 bits = size
		if size < 3 || size > 1024 {
			// Invalid header, skip this SOM byte and resync
			p.buf = p.buf[1:]
			continue
		}

		totalLen := 1 + 2 + size + 1
		if len(p.buf) < totalLen {
			// Wait for more bytes
			break
		}

		if p.buf[totalLen-1] != EomByte {
			// Bad framing, skip SOM byte and resync
			p.buf = p.buf[1:]
			continue
		}

		msgID := p.buf[3]
		payloadLen := size - 3
		payload := make([]byte, payloadLen)
		copy(payload, p.buf[4:4+payloadLen])

		gotCRC := binary.LittleEndian.Uint16(p.buf[4+payloadLen : 6+payloadLen])
		wantCRC := crc16CCITT(p.buf[3 : 4+payloadLen])
		// Some firmware versions swap CRC bytes on incoming packets; accept either order
		wantCRCSwapped := (wantCRC>>8) | (wantCRC<<8)
		if gotCRC == wantCRC || gotCRC == wantCRCSwapped {
			out = append(out, SppPacket{
				MsgID:   msgID,
				Payload: payload,
			})
			p.buf = p.buf[totalLen:]
		} else {
			p.buf = p.buf[1:]
		}
	}

	return out
}

// ParseNoiseControlFromPacket extracts NoiseControlMode if the packet carries it.
func ParseNoiseControlFromPacket(pkt SppPacket) (NoiseControlMode, error) {
	switch pkt.MsgID {
	case MsgIDNoiseControlsUpdate:
		if len(pkt.Payload) >= 1 {
			return NoiseControlMode(pkt.Payload[0]), nil
		}
	case MsgIDExtendedStatusUpdated:
		if len(pkt.Payload) > 12 {
			return NoiseControlMode(pkt.Payload[12]), nil
		}
	}
	return ModeUnknown, errors.New("not a noise control packet")
}
