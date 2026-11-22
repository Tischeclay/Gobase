package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

const dataFile = "books.json"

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

// NewLibrary 创建书库。
func NewLibrary(books []Book) *Library {
	// 复制切片，避免调用方之后修改原切片影响书库。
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

// loadBooks 从 JSON 文件读取图书。
func loadBooks(path string) ([]Book, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取图书文件：%w", err)
	}

	var books []Book
	if err := json.Unmarshal(data, &books); err != nil {
		return nil, fmt.Errorf("解析图书 JSON：%w", err)
	}

	return books, nil
}

// saveBooks 将图书保存为格式化的 JSON 文件。
func saveBooks(path string, books []Book) error {
	data, err := json.MarshalIndent(books, "", "  ")
	if err != nil {
		return fmt.Errorf("转换图书数据为 JSON：%w", err)
	}

	// 追加换行，让 JSON 文件更方便查看。
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入图书文件：%w", err)
	}

	return nil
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

// readInput 显示提示并读取一行输入。
// 返回 false 表示输入结束，例如用户按下 Ctrl+D。
func readInput(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)

	if !scanner.Scan() {
		return "", false
	}

	return strings.TrimSpace(scanner.Text()), true
}

// saveAfterChange 在数据变更后保存书库。
// 如果保存失败，返回错误，避免程序继续执行更多操作。
func saveAfterChange(library *Library) error {
	if err := saveBooks(dataFile, library.List()); err != nil {
		return fmt.Errorf("操作已在内存中完成，但保存失败：%w", err)
	}

	fmt.Println("已保存到", dataFile)
	return nil
}

func run() error {
	books, err := loadBooks(dataFile)

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// 文件存在但无法读取或 JSON 损坏时，报告错误，不覆盖文件。
			return err
		}

		// 第一次运行时使用初始数据。
		books = []Book{
			{ID: "B001", Title: "Go语言入门"},
			{ID: "B002", Title: "计算机网络", Borrowed: true},
			{ID: "B003", Title: "操作系统"},
		}

		// 首次运行也保存初始数据，之后启动便可以从文件读取。
		if err := saveBooks(dataFile, books); err != nil {
			return err
		}
		fmt.Println("已创建初始图书数据：", dataFile)
	}

	library := NewLibrary(books)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n===== 图书借阅系统 =====")
		fmt.Println("1. 查看全部图书")
		fmt.Println("2. 查看可借图书")
		fmt.Println("3. 查找图书")
		fmt.Println("4. 添加图书")
		fmt.Println("5. 借出图书")
		fmt.Println("6. 归还图书")
		fmt.Println("7. 删除图书")
		fmt.Println("0. 退出")

		choice, ok := readInput(scanner, "请选择：")
		if !ok {
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("读取终端输入：%w", err)
			}
			fmt.Println("\n输入结束，程序退出。")
			return nil
		}

		switch choice {
		case "1":
			printBooks(library.List())

		case "2":
			printBooks(library.Available())

		case "3":
			id, ok := readInput(scanner, "请输入图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			book, found := library.Find(id)
			if !found {
				fmt.Println("没有找到这本书")
				continue
			}
			printBooks([]Book{book})

		case "4":
			id, ok := readInput(scanner, "请输入图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			title, ok := readInput(scanner, "请输入书名：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			if err := library.Add(Book{ID: id, Title: title}); err != nil {
				fmt.Println("添加失败：", err)
				continue
			}
			fmt.Println("添加成功")
			if err := saveAfterChange(library); err != nil {
				return err
			}

		case "5":
			id, ok := readInput(scanner, "请输入要借出的图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			if err := library.Borrow(id); err != nil {
				fmt.Println("借出失败：", err)
				continue
			}
			fmt.Println("借出成功")
			if err := saveAfterChange(library); err != nil {
				return err
			}

		case "6":
			id, ok := readInput(scanner, "请输入要归还的图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			if err := library.Return(id); err != nil {
				fmt.Println("归还失败：", err)
				continue
			}
			fmt.Println("归还成功")
			if err := saveAfterChange(library); err != nil {
				return err
			}

		case "7":
			id, ok := readInput(scanner, "请输入要删除的图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			if err := library.Delete(id); err != nil {
				fmt.Println("删除失败：", err)
				continue
			}
			fmt.Println("删除成功")
			if err := saveAfterChange(library); err != nil {
				return err
			}

		case "0":
			fmt.Println("再见！")
			return nil

		default:
			fmt.Println("无效选项，请输入 0～7。")
		}
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "程序错误：", err)
		os.Exit(1)
	}
}
