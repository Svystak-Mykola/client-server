package repository

import (
	"errors"
	"practice4/internal/domain"
	"sort"
	"sync"
)

type DeviceRepository interface {
	GetAll() []domain.Device
	GetByID(string) (domain.Device, bool)
	Create(domain.Device) error
	Update(string, domain.Device) bool
	Delete(string) bool
}

type Memory struct {
	mu      sync.RWMutex
	devices map[string]domain.Device
}

func New() *Memory { return &Memory{devices: make(map[string]domain.Device)} }
func (m *Memory) GetAll() []domain.Device {
	m.mu.RLock()
	list := make([]domain.Device, 0, len(m.devices))
	for _, d := range m.devices {
		list = append(list, d)
	}
	m.mu.RUnlock()
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}
func (m *Memory) GetByID(id string) (domain.Device, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.devices[id]
	return d, ok
}
func (m *Memory) Create(d domain.Device) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.devices[d.ID]; ok {
		return errors.New("duplicate device ID")
	}
	m.devices[d.ID] = d
	return nil
}
func (m *Memory) Update(id string, d domain.Device) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.devices[id]; !ok {
		return false
	}
	d.ID = id
	m.devices[id] = d
	return true
}
func (m *Memory) Delete(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.devices[id]; !ok {
		return false
	}
	delete(m.devices, id)
	return true
}
