package virtio

const (
	MMIOMagicValue      = 0x000
	MMIOVersion         = 0x004
	MMIODeviceID        = 0x008
	MMIODeviceFeatures  = 0x010
	MMIDriverFeatures   = 0x020
	MMIOQueueSel        = 0x030
	MMIOQueueNumMax     = 0x034
	MMIOQueueNum        = 0x038
	MMIOQueueReady      = 0x044
	MMIOQueueNotify     = 0x050
	MMIOInterruptStatus = 0x060
	MMIOInterruptACK    = 0x064
	MMIOStatus          = 0x070
	MMIOQueueDescLow    = 0x080
	MMIOQueueDescHigh   = 0x084
	MMIOQueueAvailLow   = 0x090
	MMIOQueueAvailHigh  = 0x094
	MMIOQueueUsedLow    = 0x0a0
	MMIOQueueUsedHigh   = 0x0a4
)

const (
	StatusACK        = 1
	StatusDriver     = 2
	StatusFeaturesOK = 8
	StatusDriverOK   = 4
	StatusFailed     = 128
)

type Device struct {
	Base        uintptr
	DeviceID    uint32
	Status      uint32
	QueueCount  uint32
	Initialized bool
}

var device Device

func Reset(base uintptr) bool {
	if base == 0 {
		return false
	}
	device = Device{Base: base}
	return true
}

func SetStatus(status uint32) {
	device.Status |= status
}

func GetStatus() uint32 { return device.Status }

func MarkInitialized() {
	device.Initialized = true
	SetStatus(StatusACK | StatusDriver | StatusFeaturesOK | StatusDriverOK)
}

func IsInitialized() bool { return device.Initialized }
