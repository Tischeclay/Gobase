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

	if err := library.Borrow("B001"); err != nil {
		t.Fatalf("借出图书失败：%v", err)
	}

	book, found := library.Find("B001")
	if !found {
		t.Fatal("借出后图书应该仍然存在")
	}
	if !book.Borrowed {
		t.Fatal("借出后 Borrowed 应该为 true")
	}
}

func TestLibraryBorrowRejectsAlreadyBorrowedBook(t *testing.T) {
	library := NewLibrary([]Book{
		{ID: "B001", Title: "Go语言入门"},
	})

	// 第一次借出应成功。
	if err := library.Borrow("B001"); err != nil {
		t.Fatalf("第一次借出失败：%v", err)
	}

	// 第二次借出同一本书应返回错误。
	if err := library.Borrow("B001"); err == nil {
		t.Fatal("重复借出应该返回错误")
	}

	// 确认书仍然是已借出状态。
	book, found := library.Find("B001")
	if !found || !book.Borrowed {
		t.Fatal("重复借出后，图书应保持已借出状态")
	}
}

func TestLibraryReturn(t *testing.T) {
	library := NewLibrary([]Book{
		{ID: "B001", Title: "Go语言入门", Borrowed: true},
	})

	if err := library.Return("B001"); err != nil {
		t.Fatalf("归还图书失败：%v", err)
	}

	book, found := library.Find("B001")
	if !found {
		t.Fatal("归还后图书应该仍然存在")
	}
	if book.Borrowed {
		t.Fatal("归还后 Borrowed 应该为 false")
	}
}
