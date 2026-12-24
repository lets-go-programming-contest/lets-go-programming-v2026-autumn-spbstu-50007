package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/damnianx/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfacesExpected = errors.New("expected interfaces error")

type rowTestWifi struct {
	addrs       []string
	errExpected error
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	cases := []rowTestWifi{
		{addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"}, errExpected: nil},
		{addrs: nil, errExpected: errInterfacesExpected},
		{addrs: []string{}, errExpected: nil},
	}

	mockWifi := NewWiFiHandle(t)
	wifiService := wifi.New(mockWifi)

	for index, row := range cases {
		mockWifi.On("Interfaces").Unset()

		mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

		actualAddrs, err := wifiService.GetAddresses()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "case:%d", index)
			require.Nil(t, actualAddrs, "case:%d", index)

			continue
		}

		require.NoError(t, err, "case:%d", index)
		require.Equal(t, parseMACs(row.addrs), actualAddrs, "case:%d", index)
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	wifiService := wifi.New(mockWifi)

	names := []string{"wlan0", "wlan1"}
	expectedIfaces := make([]*mdwifi.Interface, 0, len(names))

	for index, name := range names {
		expectedIfaces = append(expectedIfaces, &mdwifi.Interface{
			Index:        index + 1,
			Name:         name,
			HardwareAddr: parseMAC(fmt.Sprintf("00:11:22:33:44:%02x", index)),
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		})
	}

	mockWifi.On("Interfaces").Return(expectedIfaces, nil)

	actualNames, err := wifiService.GetNames()

	require.NoError(t, err)
	require.Equal(t, names, actualNames)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	wifiService := wifi.New(mockWifi)

	mockWifi.On("Interfaces").Return([]*mdwifi.Interface{}, nil)

	actualNames, err := wifiService.GetNames()

	require.NoError(t, err)
	require.Empty(t, actualNames)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	wifiService := wifi.New(mockWifi)

	mockWifi.On("Interfaces").Return(nil, errInterfacesExpected)

	actualNames, err := wifiService.GetNames()

	require.ErrorIs(t, err, errInterfacesExpected)
	require.Contains(t, err.Error(), "getting interfaces")
	require.Nil(t, actualNames)
}

func mockIfaces(addrs []string) []*mdwifi.Interface {
	interfaces := make([]*mdwifi.Interface, 0, len(addrs))

	for index, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		interfaces = append(interfaces, &mdwifi.Interface{
			Index:        index + 1,
			Name:         fmt.Sprintf("eth%d", index+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		})
	}

	return interfaces
}

func parseMACs(macStr []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStr))

	for _, addr := range macStr {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}
