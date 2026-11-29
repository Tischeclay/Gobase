package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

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
func TestLibraryDelete(t *testing.T) {
	library := NewLibrary([]Book{
		{ID: "B001", Title: "Go语言入门"},
		{ID: "B002", Title: "计算机网络", Borrowed: true},
	})

	// 未借出的图书应能删除。
	if err := library.Delete("B001"); err != nil {
		t.Fatalf("删除未借出的图书失败：%v", err)
	}
	if _, found := library.Find("B001"); found {
		t.Fatal("删除后不应该还能找到 B001")
	}

	// 已借出的图书不能删除。
	if err := library.Delete("B002"); err == nil {
		t.Fatal("删除已借出的图书应该返回错误")
	}
	if _, found := library.Find("B002"); !found {
		t.Fatal("删除失败后，B002 应该仍然存在")
	}
}

func TestLibrary_Add(t *testing.T) {
	library := NewLibrary(nil)

	if err := library.Add(Book{ID: "B001", Title: "Go语言入门"}); err != nil {
		t.Fatalf("添加有效图书失败：%v", err)
	}

	if _, found := library.Find("B001"); !found {
		t.Fatal("添加成功后应该能找到 B001")
	}

	if err := library.Add(Book{Title: "没有编号的书"}); err == nil {
		t.Fatal("空编号应该添加失败")
	}

	if err := library.Add(Book{ID: "B002", Title: ""}); err == nil {
		t.Fatal("空书名应该添加失败")
	}
}

func TestLibraryListAndAvaliable(t *testing.T) {
	library := NewLibrary([]Book{
		{ID: "B002", Title: "网络", Borrowed: true},
		{ID: "B001", Title: "Go"},
	})

	all := library.List()
	if len(all) != 2 {
		t.Fatalf("全部图书数量 = %d， 想要2", len(all))
	}
	if all[0].ID != "B001" {
		t.Fatalf("List 应该按编号排序，第一本是 %s", all[0].ID)
	}
	available := library.Available()
	if len(available) != 1 || available[0].ID != "B001" {
		t.Fatalf("可借图书结果不符合预期：%v", available)
	}
}

func TestSaveAndLoadBooks(t *testing.T) {
	// t.TempDir()会创建临时目录，当测试结束Go会自动清理
	path := filepath.Join(t.TempDir(), "books.json")

	want := []Book{
		{ID: "B001", Title: "Go语言入门"},
		{ID: "B002", Title: "计算机网络", Borrowed: true},
	}
	// 保存到真实文件
	if err := saveBooks(path, want); err != nil {
		t.Fatalf("保存图书失败: %v", err)
	}

	// 再从文件读取
	got, err := loadBooks(path)
	if err != nil {
		t.Fatalf("读取图书失败: %v", err)
	}

	// 比较读回来的数据和原数据
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("读回的数据不一致: 得到%v, 预期%#v", got, want)
	}
}
