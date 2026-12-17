package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	osdp "github.com/verkada/go-osdp"
)

func TestPacketCreationFromBytes(t *testing.T) {
	payload := []byte{0x53, 0x00, 0x08, 0x00, 0x04, 0x40, 0x89, 0x8E}
	osdpPacket, err := osdp.NewPacketFromBytes(payload)
	if err != nil {
		t.Log(err)
		t.Errorf("Unable to Create Packet From Bytes")
		return
	}
	secure := osdpPacket.IsSecure()
	require.Equal(t, false, secure)

	payload = []byte{0x53, 0x3D, 0x0E, 0x00, 0x0C, 0x02, 0x15, 0x60, 0x00, 0x00, 0x00, 0x00, 0xDB, 0x9A}
	osdpPacket, err = osdp.NewPacketFromBytes(payload)
	if err != nil {
		t.Log(err)
		t.Errorf("Unable to Create Packet From Bytes")
		return
	}
	secure = osdpPacket.IsSecure()
	require.Equal(t, true, secure)
}

func TestSecurePacketCreationFromBytes(t *testing.T) {
	payload := []byte{0x53, 0x3D, 0x13, 0x00, 0x0D, 0x03, 0x11, 0x00, 0x76, 0xDA, 0x5E, 0x41, 0x7D, 0xC4, 0x68, 0xEE, 0xC9, 0x21, 0x7B}
	osdpPacket, err := osdp.NewPacketFromBytes(payload)
	if err != nil {
		t.Log(err)
		t.Errorf("Unable to Create Packet From Bytes")
		return
	}
	secure := osdpPacket.IsSecure()
	require.Equal(t, true, secure)
}

func TestPacketCreationACK(t *testing.T) {
	osdpPacket, err := osdp.NewPacket(osdp.REPLY_ACK, 0x00, []byte{}, 0x00, true)
	if err != nil {
		t.Log(err)
		t.Errorf("Unable to Create OSDP Packet")
		return
	}

	correctMessage := []byte{0x53, 0x00, 0x08, 0x00, 0x04, 0x40, 0x89, 0x8E}
	osdpPacketBytes := osdpPacket.ToBytes()
	require.Equal(t, correctMessage, osdpPacketBytes)
}

func TestPacketCreationNAK(t *testing.T) {
	osdpPacket, err := osdp.NewPacket(osdp.REPLY_NAK, 0x00, []byte{0x01}, 0x00, true)
	if err != nil {
		t.Log(err)
		t.Errorf("Unable to Create OSDP Packet")
		return
	}

	correctMessage := []byte{0x53, 0x00, 0x09, 0x00, 0x04, 0x41, 0x01, 0x07, 0x70}
	osdpPacketBytes := osdpPacket.ToBytes()
	require.Equal(t, correctMessage, osdpPacketBytes)
}

func TestPacketCreationPOLL(t *testing.T) {
	osdpPacket, err := osdp.NewPacket(osdp.CMD_POLL, 0x65, []byte{}, 0x00, true)
	if err != nil {
		t.Log(err)
		t.Errorf("Unable to Create OSDP Packet")
		return
	}

	correctMessage := []byte{0x53, 0x65, 0x08, 0x00, 0x04, 0x60, 0x60, 0x90}
	osdpPacketBytes := osdpPacket.ToBytes()
	require.Equal(t, correctMessage, osdpPacketBytes)
}

func TestPacketCreationCardScan(t *testing.T) {
	card := []byte("00000000010011100011010101")
	osdpPacket, err := osdp.NewPacket(osdp.REPLY_RAW, 0x00, card, 0x00, true)
	if err != nil {
		t.Log(err)
		t.Errorf("Unable to Create OSDP Packet")
		return
	}

	correctMessage := []byte{
		0x53, 0x00, 0x22, 0x00, 0x04, 0x50, 0x30, 0x30, 0x30,
		0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x31, 0x30, 0x30,
		0x31, 0x31, 0x31, 0x30, 0x30, 0x30, 0x31, 0x31, 0x30,
		0x31, 0x30, 0x31, 0x30, 0x31, 0xFE, 0x40,
	}
	osdpPacketBytes := osdpPacket.ToBytes()
	require.Equal(t, correctMessage, osdpPacketBytes)
}

func TestPacketDecodeACK(t *testing.T) {
	msgToDecode := []byte{0x53, 0x00, 0x08, 0x00, 0x04, 0x40, 0x89, 0x8E}
	decodedPacket, err := osdp.NewPacketFromBytes(msgToDecode)
	if err != nil {
		t.Errorf("Unable to Decode OSDP Packet: %v", err.Error())
		return
	}

	correctPacket, err := osdp.NewPacket(osdp.REPLY_ACK, 0x00, []byte{}, 0x00, true)
	if err != nil {
		t.Errorf("Unable to Create OSDP Packet: %v", err.Error())
		return
	}

	require.Equal(t, correctPacket, decodedPacket)
}

func TestPacketDecodeCardScan(t *testing.T) {
	msgToDecode := []byte{
		0x53, 0x00, 0x22, 0x00, 0x04, 0x50, 0x30, 0x30, 0x30,
		0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x31, 0x30, 0x30,
		0x31, 0x31, 0x31, 0x30, 0x30, 0x30, 0x31, 0x31, 0x30,
		0x31, 0x30, 0x31, 0x30, 0x31, 0xFE, 0x40,
	}
	decodedPacket, err := osdp.NewPacketFromBytes(msgToDecode)
	if err != nil {
		t.Errorf("Unable to Decode OSDP Packet: %v", err.Error())
		return
	}
	card := []byte("00000000010011100011010101")
	correctPacket, err := osdp.NewPacket(osdp.REPLY_RAW, 0x00, card, 0x00, true)
	if err != nil {
		t.Errorf("Unable to Create OSDP Packet: %v", err)
		return
	}

	require.Equal(t, correctPacket, decodedPacket)
}

func TestMessageReceive(t *testing.T) {
	transceiver := &MockTransceiver{timesCalled: 0}
	messenger := osdp.NewOSDPMessenger(transceiver, false)

	correctMessage := &osdp.OSDPMessage{MessageCode: 0x40, PeripheralAddress: 0x00, MessageData: []byte{}, SequenceNumber: 0x00}
	message, err := messenger.ReceiveResponse(1 * time.Second)
	if err != nil {
		t.Errorf("Error while Receiving Message response: %v", err.Error())
		return
	}
	require.Equal(t, correctMessage, message)
}

// func TestMessageReceiveTimeout(t *testing.T) {
// 	transceiver := &SlowTransceiver{}
// 	messenger := osdp.NewOSDPMessenger(transceiver, false)
// 	_, err := messenger.ReceiveResponse(200 * time.Millisecond)
// 	require.Equal(t, osdp.OSDPReceiveTimeoutError, err)
// 	correctMessage := &osdp.OSDPMessage{MessageCode: 0x40, PeripheralAddress: 0x00, MessageData: []byte{}}
// 	message, err := messenger.ReceiveResponse(400 * time.Millisecond)
// 	if err != nil {
// 		t.Errorf("Error while Receiving Message response: %v", err.Error())
// 		return
// 	}
// 	require.Equal(t, correctMessage, message)
// }

// Secure frames with SEC_BLK_LEN < 2 previously underflowed the offset math and
// read the CRC bytes past the end of the buffer, panicking the caller.
func TestPacketFromBytesShortSecureBlockLength(t *testing.T) {
	cases := []struct {
		name    string
		payload []byte
	}{
		{"SEC_BLK_LEN=0", append([]byte{0x53, 0x80, 0x04, 0x01, 0x08, 0x00}, make([]byte, 255)...)},
		{"SEC_BLK_LEN=1", append([]byte{0x53, 0x80, 0x06, 0x01, 0x08, 0x01}, make([]byte, 256)...)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NotPanics(t, func() {
				_, err := osdp.NewPacketFromBytes(tc.payload)
				require.Equal(t, osdp.InvalidSecureBlockLengthError, err)
			})
		})
	}
}

// Sweep malformed headers to make sure NewPacketFromBytes never panics.
func TestPacketFromBytesMalformedNoPanic(t *testing.T) {
	for _, ctrl := range []byte{0x00, 0x04, 0x08, 0x0C} {
		for secBlkLen := 0; secBlkLen < 256; secBlkLen++ {
			for msgLen := 0; msgLen < 600; msgLen += 3 {
				for delta := -2; delta <= 3; delta++ {
					size := msgLen + delta
					if size < 6 {
						continue
					}
					payload := make([]byte, size)
					copy(payload, []byte{0x53, 0x80, byte(msgLen), byte(msgLen >> 8), ctrl, byte(secBlkLen)})
					func() {
						defer func() {
							if r := recover(); r != nil {
								t.Fatalf("panic ctrl=%#x secBlkLen=%d msgLen=%d size=%d: %v", ctrl, secBlkLen, msgLen, size, r)
							}
						}()
						osdp.NewPacketFromBytes(payload)
					}()
				}
			}
		}
	}
}
