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

func TestLibraryBorrow(t *testing.T) {
	library := NewLibrary([]Book{
		{ID: "B001", Title: "Go语言入门"},
	})

	// 借出应成功。
	if err := library.Borrow("B001"); err != nil {
		t.Fatalf("借出图书失败：%v", err)
	}

	// 再查一次，确认书的状态确实变成了已借出。
	book, found := library.Find("B001")
	if !found {
		t.Fatal("借出后图书应该仍然存在")
	}
	if !book.Borrowed {
		t.Fatal("借出后 Borrowed 应该为 true")
	}
}
