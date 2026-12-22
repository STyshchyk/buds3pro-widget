//go:build windows

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	afBth          = 32
	sockStream     = 1
	bthProtoRfcomm = 3
	invalidSocket  = ^uintptr(0)
)

var (
	modWs2_32   = syscall.NewLazyDLL("ws2_32.dll")
	modBthProps = syscall.NewLazyDLL("bthprops.cpl")

	procWSAStartup         = modWs2_32.NewProc("WSAStartup")
	procSocket             = modWs2_32.NewProc("socket")
	procConnect            = modWs2_32.NewProc("connect")
	procSend               = modWs2_32.NewProc("send")
	procRecv               = modWs2_32.NewProc("recv")
	procCloseSocket        = modWs2_32.NewProc("closesocket")
	procShutdown           = modWs2_32.NewProc("shutdown")
	procWSAGetLastError    = modWs2_32.NewProc("WSAGetLastError")
	procBthFindFirstDevice = modBthProps.NewProc("BluetoothFindFirstDevice")
	procBthFindNextDevice  = modBthProps.NewProc("BluetoothFindNextDevice")
	procBthFindDeviceClose = modBthProps.NewProc("BluetoothFindDeviceClose")
)

// Samsung Galaxy Buds3 Pro SPP UUID: 2e73a4ad-332d-41fc-90e2-16bef06523f2
var sppNewGUID = [16]byte{
	0xad, 0xa4, 0x73, 0x2e, // Data1 LE: 0x2e73a4ad
	0x2d, 0x33, // Data2 LE: 0x332d
	0xfc, 0x41, // Data3 LE: 0x41fc
	0x90, 0xe2, 0x16, 0xbe, 0xf0, 0x65, 0x23, 0xf2, // Data4
}

type systemTime struct {
	Year         uint16
	Month        uint16
	DayOfWeek    uint16
	Day          uint16
	Hour         uint16
	Minute       uint16
	Second       uint16
	Milliseconds uint16
}

type bluetoothDeviceSearchParams struct {
	Size                 uint32
	ReturnAuthenticated  int32
	ReturnRemembered     int32
	ReturnUnknown        int32
	ReturnConnected      int32
	IssueInquiry         int32
	TimeoutMultiplier    uint8
	_                    [7]byte
	Radio                uintptr
}

type bluetoothDeviceInfo struct {
	Size          uint32
	_             uint32
	Address       uint64
	ClassOfDevice uint32
	Connected     int32
	Remembered    int32
	Authenticated int32
	LastSeen      systemTime
	LastUsed      systemTime
	Name          [248]uint16
}

type btDevice struct {
	Name      string
	Address   uint64
	Connected bool
}

func initWinsock() error {
	var data [408]byte
	r, _, _ := procWSAStartup.Call(uintptr(0x0202), uintptr(unsafe.Pointer(&data[0])))
	if r != 0 {
		return fmt.Errorf("WSAStartup failed: %d", r)
	}
	return nil
}

func findBudsDevice() (*btDevice, error) {
	params := bluetoothDeviceSearchParams{
		Size:                uint32(unsafe.Sizeof(bluetoothDeviceSearchParams{})),
		ReturnAuthenticated: 1,
		ReturnRemembered:    1,
		ReturnConnected:     1,
	}
	var info bluetoothDeviceInfo
	info.Size = uint32(unsafe.Sizeof(info))

	hFind, _, _ := procBthFindFirstDevice.Call(
		uintptr(unsafe.Pointer(&params)),
		uintptr(unsafe.Pointer(&info)),
	)
	if hFind == 0 {
		return nil, errors.New("Bluetooth пристрої не знайдено")
	}
	defer procBthFindDeviceClose.Call(hFind)

	var best *btDevice
	bestScore := -1

	for {
		name := syscall.UTF16ToString(info.Name[:])
		lower := strings.ToLower(name)
		score := -1
		if lower == "sv.yurie_buds3pro" {
			score = 20
		} else if strings.Contains(lower, "buds3 pro") || strings.Contains(lower, "buds3pro") {
			score = 10
		} else if strings.Contains(lower, "buds3") {
			score = 6
		} else if strings.Contains(lower, "galaxy buds") {
			score = 3
		}
		if score > 0 {
			if info.Connected != 0 {
				score += 100
			}
			if score > bestScore {
				bestScore = score
				best = &btDevice{
					Name:      name,
					Address:   info.Address,
					Connected: info.Connected != 0,
				}
			}
		}

		info = bluetoothDeviceInfo{Size: uint32(unsafe.Sizeof(info))}
		ok, _, _ := procBthFindNextDevice.Call(hFind, uintptr(unsafe.Pointer(&info)))
		if ok == 0 {
			break
		}
	}

	if best == nil {
		return nil, errors.New("Galaxy Buds3 Pro не знайдено серед спарених")
	}
	return best, nil
}

// buildSockaddrBth constructs a 1-byte packed SOCKADDR_BTH (30 bytes).
func buildSockaddrBth(btAddr uint64, guid [16]byte) [30]byte {
	var sa [30]byte
	binary.LittleEndian.PutUint16(sa[0:2], afBth)
	binary.LittleEndian.PutUint64(sa[2:10], btAddr)
	copy(sa[10:26], guid[:])
	binary.LittleEndian.PutUint32(sa[26:30], 0) // port 0 = resolve via SDP
	return sa
}

// BudsClient manages the RFCOMM SPP connection to Samsung Galaxy Buds3 Pro.
type BudsClient struct {
	mu           sync.Mutex
	sock         uintptr
	connected    bool
	connecting   bool
	deviceName   string
	deviceAddr   uint64
	statusText   string
	currentMode  NoiseControlMode
	onStateEvent func()
}

func NewBudsClient(onStateEvent func()) *BudsClient {
	name := "Galaxy Buds3 Pro"
	var addr uint64
	if dev, err := findBudsDevice(); err == nil {
		name = dev.Name
		addr = dev.Address
	}
	return &BudsClient{
		sock:         invalidSocket,
		currentMode:  ModeUnknown,
		deviceName:   name,
		deviceAddr:   addr,
		statusText:   name + " · Відключено",
		onStateEvent: onStateEvent,
	}
}

func (c *BudsClient) State() (connected bool, connecting bool, deviceName string, status string, mode NoiseControlMode) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected, c.connecting, c.deviceName, c.statusText, c.currentMode
}

// nudgeWindowsAudio asks Windows Bluetooth stack (via WinRT) to wake/reconnect audio profiles for the paired Buds.
func nudgeWindowsAudio(btAddr uint64) {
	if btAddr == 0 {
		return
	}
	script := fmt.Sprintf(
		`$null = [Windows.Devices.Bluetooth.BluetoothDevice,Windows.Devices.Bluetooth,ContentType=WindowsRuntime]; `+
			`$dev = [Windows.Devices.Bluetooth.BluetoothDevice]::FromBluetoothAddressAsync(%d).GetAwaiter().GetResult(); `+
			`if ($dev) { $null = $dev.GetRfcommServicesAsync([Windows.Devices.Bluetooth.BluetoothCacheMode]::Uncached).GetAwaiter().GetResult() }`,
		btAddr,
	)
	cmd := execCommandHidden("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	_ = cmd.Run()
}

func (c *BudsClient) Connect() error {
	c.mu.Lock()
	if c.connected && c.sock != invalidSocket {
		c.mu.Unlock()
		return nil
	}
	if c.connecting {
		c.mu.Unlock()
		return nil
	}
	c.connecting = true
	c.statusText = c.deviceName + " · Підключення..."
	c.mu.Unlock()
	c.notify()

	dev, err := findBudsDevice()
	if err != nil {
		c.setDisconnected(err.Error())
		return err
	}

	c.mu.Lock()
	c.deviceName = dev.Name
	c.deviceAddr = dev.Address
	c.mu.Unlock()

	// If Buds are currently on phone (not connected to PC), nudge Windows Bluetooth stack in parallel
	if !dev.Connected {
		go nudgeWindowsAudio(dev.Address)
	}

	sock, _, _ := procSocket.Call(afBth, sockStream, bthProtoRfcomm)
	if sock == invalidSocket {
		code, _, _ := procWSAGetLastError.Call()
		msg := fmt.Sprintf("Помилка сокета (%d)", code)
		c.setDisconnected(msg)
		return errors.New(msg)
	}

	sa := buildSockaddrBth(dev.Address, sppNewGUID)
	r, _, _ := procConnect.Call(sock, uintptr(unsafe.Pointer(&sa[0])), uintptr(len(sa)))
	if r != 0 {
		code, _, _ := procWSAGetLastError.Call()
		procCloseSocket.Call(sock)
		msg := fmt.Sprintf("%s · Не вдалося (%d)", dev.Name, code)
		c.setDisconnected(msg)
		return errors.New(msg)
	}

	c.mu.Lock()
	c.sock = sock
	c.connected = true
	c.connecting = false
	c.deviceName = dev.Name
	c.statusText = dev.Name
	c.mu.Unlock()
	c.notify()

	go c.readLoop(sock)
	return nil
}

func (c *BudsClient) Disconnect() {
	c.mu.Lock()
	sock := c.sock
	c.sock = invalidSocket
	c.connected = false
	c.statusText = "Відключено"
	c.mu.Unlock()

	if sock != invalidSocket {
		procShutdown.Call(sock, 2)
		procCloseSocket.Call(sock)
	}
	c.notify()
}

func (c *BudsClient) SetNoiseControl(mode NoiseControlMode) error {
	c.mu.Lock()
	sock := c.sock
	connected := c.connected
	c.mu.Unlock()

	if !connected || sock == invalidSocket {
		if err := c.Connect(); err != nil {
			return err
		}
		c.mu.Lock()
		sock = c.sock
		c.mu.Unlock()
	}

	pkt := EncodeSetNoiseControl(mode)
	sent, _, _ := procSend.Call(sock, uintptr(unsafe.Pointer(&pkt[0])), uintptr(len(pkt)), 0)
	if int32(sent) <= 0 {
		c.Disconnect()
		return errors.New("помилка відправки команди")
	}

	// Optimistically update UI mode immediately; incoming packet will confirm
	c.mu.Lock()
	c.currentMode = mode
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *BudsClient) readLoop(sock uintptr) {
	var parser StreamParser
	buf := make([]byte, 512)

	for {
		n, _, _ := procRecv.Call(sock, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
		count := int32(n)
		if count <= 0 {
			break
		}
		pkts := parser.Feed(buf[:count])
		for _, pkt := range pkts {
			if mode, err := ParseNoiseControlFromPacket(pkt); err == nil {
				c.mu.Lock()
				changed := c.currentMode != mode
				c.currentMode = mode
				c.mu.Unlock()
				if changed {
					c.notify()
				}
			}
		}
	}

	c.mu.Lock()
	if c.sock == sock {
		c.sock = invalidSocket
		c.connected = false
		c.statusText = "Відключено"
	}
	c.mu.Unlock()
	procCloseSocket.Call(sock)
	c.notify()
}

func execCommandHidden(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

func (c *BudsClient) setDisconnected(msg string) {
	c.mu.Lock()
	c.connected = false
	c.connecting = false
	c.statusText = msg
	c.mu.Unlock()
	c.notify()
}

func (c *BudsClient) notify() {
	if c.onStateEvent != nil {
		c.onStateEvent()
	}
}

// StartAutoConnect tries to connect on startup without blocking the UI thread.
func (c *BudsClient) StartAutoConnect() {
	go func() {
		time.Sleep(300 * time.Millisecond)
		_ = c.Connect()
	}()
}
