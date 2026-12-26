package pro

import "github.com/picogo-org/package/snes/raw"

const (
	SPCUploadOK uint8 = iota
	SPCUploadInvalidImage
	SPCUploadTimeout
)

const spcPollLimit = 0xFFFF

// SPCUploadAndRun reports whether the upload completed and the jump was sent.
func SPCUploadAndRun(image []uint8, address, entry uint16) bool {
	return SPCUploadAndRunStatus(image, address, entry) == SPCUploadOK
}

// SPCUploadAndRunStatus sends a static image to ARAM using the SPC700 IPL and
// jumps to entry. It requires the IPL to be waiting at its reset handshake.
// The caller owns any readiness or command protocol after the jump.
// It returns SPCUploadInvalidImage for an empty or out-of-range image and
// SPCUploadTimeout if the IPL does not respond. Reset the APU before retrying.
func SPCUploadAndRunStatus(image []uint8, address, entry uint16) uint8 {
	if len(image) == 0 || uint32(len(image)) > 0xFFFF {
		return SPCUploadInvalidImage
	}
	size := uint16(len(image))
	if size-1 > 0xffff-address {
		return SPCUploadInvalidImage
	}
	if !beginSPCUpload(address) || !writeSPCBlock(image, 0) {
		return SPCUploadTimeout
	}
	runSPC(entry, size)
	return SPCUploadOK
}

// SPCUpload sends a matched driver and data pair as one contiguous IPL
// transfer, then starts the driver at address.
func SPCUpload(driver, data []uint8, address uint16) bool {
	driverSize := uint16(len(driver))
	if !beginSPCUpload(address) || !writeSPCBlock(driver, 0) || !writeSPCBlock(data, driverSize) {
		return false
	}
	runSPC(address, driverSize+uint16(len(data)))
	return true
}

func beginSPCUpload(address uint16) bool {
	if !waitAPUPort(0, 0xAA) || !waitAPUPort(1, 0xBB) {
		return false
	}
	raw.APUI02 = uint8(address)
	raw.APUI03 = uint8(address >> 8)
	raw.APUI01 = 1
	raw.APUI00 = 0xCC
	return waitAPUPort(0, 0xCC)
}

func writeSPCBlock(data []uint8, offset uint16) bool {
	size := uint16(len(data))
	var i uint16
	for i = 0; i < size; i++ {
		token := uint8(offset + i)
		raw.APUI01 = data[i]
		raw.APUI00 = token
		if !waitAPUPort(0, token) {
			return false
		}
	}
	return true
}

func runSPC(entry, size uint16) {
	// Advance past the next byte token to signal the end of the IPL block.
	token := uint8(size) + 2
	if token == 0 {
		token = 1
	}
	raw.APUI02 = uint8(entry)
	raw.APUI03 = uint8(entry >> 8)
	raw.APUI01 = 0
	raw.APUI00 = token
}

func waitAPUPort(port, value uint8) bool {
	for i := uint16(0); i < spcPollLimit; i++ {
		if APUReadPort(port) == value {
			return true
		}
	}
	return false
}
