package main

import "testing"

func TestLibraryAddRejectsDuplicateID(t *testing.T) {
	library := NewLibrary([]Book{
		{ID: "B001", Title: "Go语言入门"},
	})

	err := library.Add(Book{
		ID:    "B001",
		Title: "另一本书",
	})

	if err == nil {
		t.Fatal("重复编号应该添加失败")
	}
}
