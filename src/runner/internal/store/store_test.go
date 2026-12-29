package store

import (
	"errors"
	"testing"
)

func TestFileStoreCRUDAndIsolation(t *testing.T) {
	st, err := NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	rec := Record{"id": "rec-1", "name": "一班", "created_at": "2026-12-29T10:00:00Z"}
	if err := st.PutRecord("app-a", "classes", "rec-1", rec); err != nil {
		t.Fatalf("PutRecord: %v", err)
	}
	got, err := st.GetRecord("app-a", "classes", "rec-1")
	if err != nil || got["name"] != "一班" {
		t.Fatalf("GetRecord = %v, %v", got, err)
	}
	if _, err := st.GetRecord("app-b", "classes", "rec-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("跨应用读取应为 not found: %v", err)
	}
	list, err := st.ListRecords("app-a", "classes")
	if err != nil || len(list) != 1 || list[0]["id"] != "rec-1" {
		t.Fatalf("ListRecords = %v, %v", list, err)
	}
	empty, err := st.ListRecords("app-a", "missing")
	if err != nil || len(empty) != 0 {
		t.Fatalf("空实体列表 = %v, %v", empty, err)
	}
	if err := st.DeleteRecord("app-a", "classes", "rec-1"); err != nil {
		t.Fatalf("DeleteRecord: %v", err)
	}
	if err := st.DeleteRecord("app-a", "classes", "rec-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("重复删除应为 not found: %v", err)
	}
}

func TestFileStoreRejectsBadComponents(t *testing.T) {
	st, err := NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	for _, bad := range []string{"../escape", "Bad", "a/b", ""} {
		if _, err := st.ListRecords(bad, "classes"); err == nil {
			t.Errorf("非法 app %q 应报错", bad)
		}
		if err := st.PutRecord("app", "classes", bad, Record{"id": bad}); err == nil {
			t.Errorf("非法 id %q 应报错", bad)
		}
	}
}
