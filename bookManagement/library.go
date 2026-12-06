package main

import (
	"fmt"
	"sort"
	"strings"
)

// Book 表示一本图书。
type Book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Borrowed bool   `json:"borrowed"`
}

// Library 保存图书。
type Library struct {
	books []Book
}

// NewLibrary 创建书库，并复制传入的图书切片。
func NewLibrary(books []Book) *Library {
	bookCopy := make([]Book, len(books))
	copy(bookCopy, books)

	return &Library{books: bookCopy}
}

// Add 添加图书。编号和书名不能为空，编号不能重复。
// 新添加的图书默认未借出。
func (l *Library) Add(book Book) error {
	book.ID = strings.TrimSpace(book.ID)
	book.Title = strings.TrimSpace(book.Title)

	if book.ID == "" {
		return fmt.Errorf("图书编号不能为空")
	}
	if book.Title == "" {
		return fmt.Errorf("书名不能为空")
	}
	if _, found := l.Find(book.ID); found {
		return fmt.Errorf("图书编号 %s 已存在", book.ID)
	}

	book.Borrowed = false
	l.books = append(l.books, book)
	return nil
}

// List 返回按编号排序的图书列表副本。
func (l *Library) List() []Book {
	books := make([]Book, len(l.books))
	copy(books, l.books)

	sort.Slice(books, func(i, j int) bool {
		return books[i].ID < books[j].ID
	})

	return books
}

// Find 按编号查找图书。
func (l *Library) Find(id string) (Book, bool) {
	id = strings.TrimSpace(id)

	for _, book := range l.books {
		if book.ID == id {
			return book, true
		}
	}

	return Book{}, false
}

// Available 返回所有未借出的图书。
func (l *Library) Available() []Book {
	var available []Book

	for _, book := range l.List() {
		if !book.Borrowed {
			available = append(available, book)
		}
	}

	return available
}

// Borrow 借出指定图书。
func (l *Library) Borrow(id string) error {
	index := l.findIndex(id)
	if index == -1 {
		return fmt.Errorf("图书 %s 不存在", id)
	}
	if l.books[index].Borrowed {
		return fmt.Errorf("图书 %s 已经借出", id)
	}

	l.books[index].Borrowed = true
	return nil
}

// Return 归还指定图书。
func (l *Library) Return(id string) error {
	index := l.findIndex(id)
	if index == -1 {
		return fmt.Errorf("图书 %s 不存在", id)
	}
	if !l.books[index].Borrowed {
		return fmt.Errorf("图书 %s 当前未借出", id)
	}

	l.books[index].Borrowed = false
	return nil
}

// Delete 删除未借出的图书。
func (l *Library) Delete(id string) error {
	index := l.findIndex(id)
	if index == -1 {
		return fmt.Errorf("图书 %s 不存在", id)
	}
	if l.books[index].Borrowed {
		return fmt.Errorf("图书 %s 已借出，不能删除", id)
	}

	l.books = append(l.books[:index], l.books[index+1:]...)
	return nil
}

// findIndex 查找图书在内部切片中的位置，找不到时返回 -1。
func (l *Library) findIndex(id string) int {
	id = strings.TrimSpace(id)

	for i := range l.books {
		if l.books[i].ID == id {
			return i
		}
	}

	return -1
}

// printBooks 打印图书列表。
func printBooks(books []Book) {
	if len(books) == 0 {
		fmt.Println("没有图书")
		return
	}

	for _, book := range books {
		status := "可借"
		if book.Borrowed {
			status = "已借出"
		}

		fmt.Printf("%s | %s | %s\n", book.ID, book.Title, status)
	}
}
