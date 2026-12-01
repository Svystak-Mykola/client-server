package repository

import (
	"fmt"
	"practice4/internal/domain"
	"sync"
	"testing"
)

func TestMemory(t *testing.T) {
	m := New()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprint(i)
			if err := m.Create(domain.Device{ID: id}); err != nil {
				t.Error(err)
			}
			m.GetAll()
			if !m.Update(id, domain.Device{Name: "test"}) {
				t.Error("update failed")
			}
		}(i)
	}
	wg.Wait()
	if len(m.GetAll()) != 20 {
		t.Fatal("wrong count")
	}
	if !m.Delete("0") {
		t.Fatal("delete failed")
	}
	if _, ok := m.GetByID("0"); ok {
		t.Fatal("device still exists")
	}
}
