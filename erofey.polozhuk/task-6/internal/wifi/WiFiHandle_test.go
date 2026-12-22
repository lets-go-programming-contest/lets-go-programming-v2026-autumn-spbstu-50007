package wifi_test

import (
	mdwifi "github.com/mdlayher/wifi"
	mock "github.com/stretchr/testify/mock"
)

type WiFiHandle struct {
	mock.Mock
}

func (_m *WiFiHandle) Interfaces() ([]*mdwifi.Interface, error) {
	ret := _m.Called()

	if len(ret) == 0 {
		panic("no return value specified for Interfaces")
	}

	var r0 []*mdwifi.Interface

	var r1 error

	if rf, ok := ret.Get(0).(func() ([]*mdwifi.Interface, error)); ok {
		return rf()
	}

	if rf, ok := ret.Get(0).(func() []*mdwifi.Interface); ok {
		r0 = rf()
	} else if ret.Get(0) != nil {
		r0 = ret.Get(0).([]*mdwifi.Interface)
	}

	if rf, ok := ret.Get(1).(func() error); ok {
		r1 = rf()
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1
}

func NewWiFiHandle(t interface {
	mock.TestingT
	Cleanup(func())
},
) *WiFiHandle {
	mockHandle := &WiFiHandle{}
	mockHandle.Mock.Test(t)

	t.Cleanup(func() { mockHandle.AssertExpectations(t) })

	return mockHandle
}
