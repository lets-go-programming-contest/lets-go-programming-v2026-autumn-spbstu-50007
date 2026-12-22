package wifi

import (
	"bytes"
	"errors"
	"net"
	"testing"

	mdlayherwifi "github.com/mdlayher/wifi"
)

func TestGetNamesSuccess(t *testing.T) {
	interfaces := []*mdlayherwifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}

	mock := NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(interfaces, nil).Once()

	service := New(mock)
	result, err := service.GetNames()

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("Expected 2 names, got %d", len(result))
	}

	if result[0] != "wlan0" {
		t.Errorf("Expected wlan0, got %s", result[0])
	}

	if result[1] != "wlan1" {
		t.Errorf("Expected wlan1, got %s", result[1])
	}
}

func TestGetNamesEmpty(t *testing.T) {
	mock := NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, nil).Once()

	service := New(mock)
	result, err := service.GetNames()

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected no names, got %v", result)
	}
}

func TestGetNamesError(t *testing.T) {
	wantErr := errors.New("cannot list interfaces")
	mock := NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, wantErr).Once()

	service := New(mock)
	result, err := service.GetNames()

	if !errors.Is(err, wantErr) {
		t.Errorf("Expected error wrapping %v, got %v", wantErr, err)
	}

	if result != nil {
		t.Errorf("Expected nil on error, got %v", result)
	}
}

func TestGetAddressesSuccess(t *testing.T) {
	first := net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}
	second := net.HardwareAddr{0x02, 0xaa, 0xbb, 0xcc, 0xdd, 0xee}
	interfaces := []*mdlayherwifi.Interface{
		{HardwareAddr: first},
		{HardwareAddr: second},
	}

	mock := NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(interfaces, nil).Once()

	service := New(mock)
	result, err := service.GetAddresses()

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("Expected 2 addresses, got %d", len(result))
	}

	if !bytes.Equal(result[0], first) {
		t.Errorf("Expected %s, got %s", first, result[0])
	}

	if !bytes.Equal(result[1], second) {
		t.Errorf("Expected %s, got %s", second, result[1])
	}
}

func TestGetAddressesEmpty(t *testing.T) {
	mock := NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, nil).Once()

	service := New(mock)
	result, err := service.GetAddresses()

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected no addresses, got %v", result)
	}
}

func TestGetAddressesError(t *testing.T) {
	wantErr := errors.New("cannot list interfaces")
	mock := NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, wantErr).Once()

	service := New(mock)
	result, err := service.GetAddresses()

	if !errors.Is(err, wantErr) {
		t.Errorf("Expected error wrapping %v, got %v", wantErr, err)
	}

	if result != nil {
		t.Errorf("Expected nil on error, got %v", result)
	}
}
